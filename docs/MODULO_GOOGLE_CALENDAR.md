# 📅 Módulo de Integração Google Calendar (OAuth 2.0 Multi-Tenant BYOK)

Este documento descreve a arquitetura, modelo de dados, camada de segurança e criptografia, fluxo assíncrono via Asynq, catálogo de endpoints REST e interface administrativa da integração opcional e multi-tenant com o **Google Calendar (Google Agenda)** utilizando a filosofia **BYOK (*Bring Your Own Key*)**.

---

## 1. 📌 Visão Geral do Módulo

O módulo permite que cada estabelecimento comercial (`Tenant`) conecte sua própria agenda Google Calendar para sincronizar agendamentos de forma unidirecional (Agende Fácil → Google Calendar) e assíncrona via fila Asynq.

### Principais Pilares Arquiteturais:
1. **Filosofia BYOK (*Bring Your Own Key*):** A plataforma não utiliza uma conta centralizada ou Service Account compartilhada. Cada estabelecimento configura seu próprio `Client ID` e `Client Secret` obtidos no seu Google Cloud Console, garantindo isolamento total de cotas de API, limites de requisições e soberania de dados.
2. **Criptografia em Repouso (AES-256-GCM):** O `Client Secret`, `Access Token` e `Refresh Token` são gravados no banco de dados PostgreSQL cifrados com chave de 32 bytes (`ENCRYPTION_KEY` em 64 caracteres hexadecimais), vetor de inicialização (nonce) de 12 bytes gerado via `crypto/rand`, e marcados com `json:"-"` nos modelos para evitar vazamento em payloads de API ou logs.
3. **Segurança OAuth 2.0 com Anti-Tamper & Anti-Replay:**
   - O parâmetro `state` trafega no formato `base64url(payload).base64url(hmac)` assinado criptograficamente via **HMAC-SHA256** utilizando `JWT_SECRET`.
   - Um nonce aleatório é armazenado de forma atômica no Redis (`gcal:oauth:state:<nonce>` com valor `tenant_id` e TTL de 10 minutos) e consumido exclusivamente via `GetDel` (uso único), inviabilizando ataques CSRF e replay.
   - Operação **fail-closed**: caso o Redis ou `OAuthStateStore` esteja inacessível, o fluxo OAuth é bloqueado preventivamente.
4. **Centralização e Unificação de Agendamentos:**
   - Todas as criações, reagendamentos e cancelamentos originados pela Web Pública (`/agendamento/:slug`), Painel Administrativo (`/admin/agenda`) e Atendimento IA via WhatsApp (`AIChatService`) convergem no `AppointmentService`.
   - O `AppointmentService` verifica preventivamente se a integração do tenant está ativa e conectada antes de enfileirar tarefas assíncronas no Asynq, garantindo higiene de fila.
5. **Reconciliação Idempotente pelo Estado Real no Banco:**
   - A tarefa assíncrona (`task:sync_google_calendar`) avalia o estado atual do agendamento persistido no PostgreSQL. Se `apt.Status == StatusCancelled`, efetua `DELETE` idempotente no Google Calendar (tratando `404 Not Found` e `410 Gone` como sucesso).
   - Para agendamentos confirmados ou pendentes (`CONFIRMED` ou `PENDING`), realiza `Upsert` idempotente via `UpdateEvent` ou `CreateEvent` utilizando `sendUpdates=none` para não disparar notificações abusivas.
   - Para agendamentos já finalizados (`COMPLETED` ou `NO_SHOW`), não reenvia eventos à API do Google; se houver um registro `FAILED` anterior em `AppointmentCalendarSync`, limpa `last_error` e atualiza `sync_status` para `SYNCED` (quando há `external_event_id`) ou `DELETED` (quando vazio).
   - Em respostas HTTP `401` (`ErrTokenUnauthorized`), o serviço força a renovação do `access_token` e executa 1 retry automático via `callWithTokenRefresh`. Somente falhas `invalid_grant` (`ErrGoogleCalendarAuthExpired`) ou ausência/corrupção do `refresh_token` marcam a conexão como `EXPIRED` e abortam retentativas com `asynq.SkipRetry`.
   - A gravação de metadados de sincronização (`last_sync_at`, `last_error`) usa atualização parcial (`UpdateGoogleCalendarSyncMeta`), preservando tokens renovados/rotacionados e alterações concorrentes de configuração.
6. **Interface Vue 3 (`GoogleCalendarView.vue`):**
   - Rota `/admin/google-calendar` (acessível a `ADMIN_TENANT`, `ADMIN` e `ADMIN_GLOBAL`) com painel completo: seletor de estabelecimento para `ADMIN_GLOBAL` persistido em `sessionStorage`, inserção de credenciais BYOK, cópia facilitada da Redirect URI autorizada, geração de link de consentimento Google, seleção de calendário gravável (com fallback automático), status de conexão e painel de histórico/retry manual de falhas.

---

## 2. 🗄️ Modelo de Dados (GORM / PostgreSQL)

```mermaid
erDiagram
    TENANT ||--o| TENANT_GOOGLE_CALENDAR_CONFIG : "possui"
    TENANT ||--o{ APPOINTMENT_CALENDAR_SYNC : "possui"
    APPOINTMENT ||--o| APPOINTMENT_CALENDAR_SYNC : "vincula"

    TENANT_GOOGLE_CALENDAR_CONFIG {
        uuid id PK
        uuid tenant_id FK "unique"
        boolean is_enabled
        string status "DISCONNECTED | CONNECTED | EXPIRED | ERROR"
        string google_client_id
        text google_client_secret_encrypted "AES-256-GCM / json:-"
        string google_account_email
        text access_token_encrypted "AES-256-GCM / json:-"
        text refresh_token_encrypted "AES-256-GCM / json:-"
        datetime token_expires_at
        string calendar_id "default: primary"
        string calendar_summary
        datetime last_sync_at
        text last_error
        datetime created_at
        datetime updated_at
    }

    APPOINTMENT_CALENDAR_SYNC {
        uuid id PK
        uuid tenant_id FK "index / composite unique"
        uuid appointment_id FK "index / composite unique"
        string provider "GOOGLE_CALENDAR / composite unique"
        string external_calendar_id
        string external_event_id "index"
        string sync_status "PENDING | SYNCED | FAILED | DELETED"
        string last_action "CREATE | UPDATE | DELETE"
        int attempt_count
        text last_error
        datetime last_synced_at
        datetime created_at
        datetime updated_at
    }
```

---

## 3. 🔐 Arquitetura de Segurança, OAuth 2.0 & Criptografia

```mermaid
sequenceDiagram
    autonumber
    actor Admin as Admin do Tenant
    participant Web as Painel Vue 3 (/admin/google-calendar)
    participant API as Backend (Gin / GoogleCalendarService)
    participant Redis as Redis (OAuthStateStore)
    participant Google as Google OAuth 2.0

    Admin->>Web: Salva Client ID e Client Secret (BYOK)
    Web->>API: PUT /api/v1/admin/integrations/google-calendar/settings
    API-->>Web: 200 OK (Credenciais cifradas com AES-256-GCM)

    Admin->>Web: Clica em "Conectar Google Calendar"
    Web->>API: GET /api/v1/admin/integrations/google-calendar/auth-url
    Note over API,Redis: Gera payload {tenant_id, user_id, nonce, exp}<br/>Assina state (base64url(payload).base64url(hmac))<br/>e grava apenas tenant_id no Redis (TTL 10m)
    API->>Redis: SET gcal:oauth:state:<nonce> <tenant_id> EX 600
    API-->>Web: { "auth_url": "https://accounts.google.com/o/oauth2/v2/auth?..." }
    Web->>Google: Redireciona usuário para consentimento Google

    Admin->>Google: Autoriza permissão de calendário
    Google->>API: GET /api/v1/integrations/google-calendar/callback?code=...&state=...
    Note over API,Redis: Valida assinatura HMAC-SHA256 e expiração do state<br/>Executa GetDel atômico no Redis (uso único / anti-replay)
    API->>Redis: GETDEL gcal:oauth:state:<nonce>
    API->>Google: Troca code por tokens (access_token, refresh_token)
    Google-->>API: Tokens OAuth 2.0
    Note over API: Obtém e-mail da conta (GetUserEmail),<br/>criptografa tokens com AES-256-GCM e persiste no banco
    API-->>Web: Redireciona para /admin/google-calendar?status=connected (ou ?status=error&reason=...)

    Web->>API: GET /api/v1/admin/integrations/google-calendar/calendars
    API->>Google: Lista calendários graváveis (owner / writer)
    Google-->>API: Lista de calendários
    API-->>Web: Retorna calendários graváveis para seleção
```

---

## 4. ⚡ Fluxo de Sincronização Assíncrona & Reconciliação (Asynq)

```mermaid
flowchart TD
    A["Agendamento: Web Pública / Admin / WhatsApp IA"] --> B["AppointmentService"]
    B --> C[("PostgreSQL: Appointments")]
    B --> D{"Integração Google ativa e conectada?"}
    D -- Não --> E["Fim do Fluxo - Sem enqueue"]
    D -- Sim --> F["Enfileira task:sync_google_calendar (fila default)"]
    F --> G["Worker Asynq"]
    G --> H["GoogleCalendarService.SyncAppointment"]
    H --> I[("Consulta Estado Atual no PostgreSQL")]
    I --> J{"Status do Agendamento?"}
    J -- "COMPLETED ou NO_SHOW" --> Q["Ignora chamada ao Google; limpa eventual FAILED anterior (SYNCED/DELETED)"]
    J -- CANCELLED --> K["DELETE Event no Google Calendar (sendUpdates=none)"]
    K --> L["Trata 404/410 como sucesso idempotente"]
    L --> M[("Upsert Sync: DELETED + UpdateGoogleCalendarSyncMeta")]
    J -- "PENDING ou CONFIRMED" --> N["Upsert Event no Google Calendar (sendUpdates=none)"]
    N --> O[("Upsert Sync: SYNCED + UpdateGoogleCalendarSyncMeta")]
    K -. "HTTP 401 (ErrTokenUnauthorized)" .-> R["callWithTokenRefresh: força refresh do access_token (1 retry automático)"]
    N -. "HTTP 401 (ErrTokenUnauthorized)" .-> R
    R -- "Novo access_token obtido" --> S["Reexecuta operação no Google Calendar (1x)"]
    R -- "invalid_grant / ErrGoogleCalendarAuthExpired" --> P["Marca Config como EXPIRED e retorna asynq.SkipRetry"]
    H -. "Token ausente ou invalid_grant" .-> P
```

- **Tratamento de `401` vs `invalid_grant`:** Uma resposta HTTP `401` (`ErrTokenUnauthorized`) na API do Google Calendar aciona primeiro um refresh forçado do `access_token` (1 tentativa automática via `callWithTokenRefresh`). Apenas erros `invalid_grant` (`ErrGoogleCalendarAuthExpired`) — ou `refresh_token` ausente/corrompido — marcam `TenantGoogleCalendarConfig.Status = EXPIRED` e retornam `asynq.SkipRetry`.
- **Atualização parcial de metadados (`UpdateGoogleCalendarSyncMeta`):** Atualiza somente `last_sync_at` (quando informado), `last_error` e `updated_at`, preservando tokens renovados/rotacionados e alterações concorrentes no registro do tenant.
- **Limpeza de falhas em agendamentos finalizados:** Agendamentos em `COMPLETED` ou `NO_SHOW` que possuam registro `FAILED` anterior têm `last_error` limpo e `sync_status` atualizado para `SYNCED` (se houver `external_event_id`) ou `DELETED` (caso contrário), sem disparar chamadas à API do Google.

---

## 5. 🔄 Tarefas Assíncronas (Asynq + Redis)

| Tipo de Tarefa | Fila | Opções Asynq | Payload | Comportamento |
|---|---|---|---|---|
| `task:sync_google_calendar` | `default` | `MaxRetry(5)`, `Timeout(30s)` | `{"tenant_id": "uuid", "appointment_id": "uuid", "action": "CREATE\|UPDATE\|DELETE"}` | Sincroniza criação, reagendamento e cancelamento de eventos no Google Calendar do tenant de forma idempotente e não-bloqueante |

---

## 6. 🚀 Catálogo de Endpoints REST do Módulo

### 6.1 Callback Público
- `GET /api/v1/integrations/google-calendar/callback`
  - **Descrição:** Recebe o redirecionamento do Google após o consentimento do usuário.
  - **Parâmetros Query:** `code`, `state` (ou `error` em caso de recusa).
  - **Comportamento:**
    - Em sucesso, valida a assinatura HMAC-SHA256 e expiração do `state`, executa `GetDel` atômico no Redis (`gcal:oauth:state:<nonce>`), troca o `code` pelos tokens OAuth, obtém o e-mail da conta (`GetUserEmail`), cifra os tokens com AES-256-GCM, persiste no PostgreSQL e redireciona (`302 Found`) o navegador para `${FRONTEND_URL}/admin/google-calendar?status=connected`.
    - Em caso de recusa ou falha, redireciona (`302 Found`) para `${FRONTEND_URL}/admin/google-calendar?status=error&reason=<motivo>`, onde `reason` pode ser `access_denied`, `oauth_denied`, `invalid_state`, `not_configured` ou `oauth_exchange_failed`.
    - A listagem de calendários graváveis não ocorre no callback, e sim posteriormente via `GET /api/v1/admin/integrations/google-calendar/calendars` acionado pelo frontend (`GoogleCalendarView.vue`).

### 6.2 Gestão da Integração (`ADMIN_TENANT`, `ADMIN` & `ADMIN_GLOBAL`)
*Protegidos por autenticação JWT (`AuthMiddleware`), controle de perfil (`RequireRole(ADMIN_GLOBAL, ADMIN_TENANT, ADMIN)`, onde `ADMIN` é o alias legado normalizado para `ADMIN_TENANT`) e Gatekeeper de assinatura (`RequireActiveSubscription`, que libera `ADMIN_GLOBAL` irrestritamente).*

- **Operação como `ADMIN_GLOBAL`:** Deve informar o query parameter `?tenant_id=<uuid>` em todas as chamadas abaixo; caso `tenant_id` seja omitido ou possua UUID inválido, a API retorna HTTP `400 Bad Request`.
- **Principais Status Codes HTTP:**
  - `200 OK`: leitura, atualização, desconexão ou reenfileiramento concluído.
  - `302 Found`: redirecionamento do callback OAuth público para o frontend.
  - `400 Bad Request`: DTO inválido, `tenant_id` ausente/inválido para `ADMIN_GLOBAL`, `appointment_id` inválido, `calendar_id` inválido (`ErrInvalidCalendarID`), credenciais ausentes (`ErrGoogleCalendarNotConfigured`), integração desconectada (`ErrGoogleCalendarNotConnected`) ou expirada (`ErrGoogleCalendarAuthExpired`).
  - `401 Unauthorized`: token JWT ausente, inválido ou expirado.
  - `403 Forbidden`: perfil sem permissão (ex.: `OPERATOR`) ou assinatura do tenant inativa/expirada.
  - `404 Not Found`: agendamento não encontrado para o tenant em `POST .../syncs/:appointment_id/retry`.

- `GET /api/v1/admin/integrations/google-calendar/status`
  - Retorna o status da conexão (`DISCONNECTED`, `CONNECTED`, `EXPIRED`, `ERROR`), `google_client_id`, flags booleanas (`has_client_secret`, `has_credentials`, `is_enabled`), e-mail da conta conectada, ID e nome do calendário ativo, Redirect URI e contador de falhas pendentes.
- `GET /api/v1/admin/integrations/google-calendar/auth-url`
  - Gera a URL de consentimento OAuth 2.0 personalizada com o `state` anti-CSRF e anti-replay.
- `GET /api/v1/admin/integrations/google-calendar/calendars`
  - Lista os calendários graváveis (`owner` ou `writer`) da conta Google conectada para seleção pelo tenant. O client HTTP impõe leitura limitada de resposta (`2 MiB`), timeout de `15s` e teto de `20` páginas na paginação da API Google.
- `PUT /api/v1/admin/integrations/google-calendar/settings`
  - Permite configurar/atualizar `google_client_id`, `google_client_secret`, `calendar_id`, `calendar_summary` e habilitar/desabilitar a sincronização (`is_enabled`). O campo `calendar_id` é validado contra path traversal (`.`, `..`, `/`, `\`) e caracteres de controle ASCII.
- `POST /api/v1/admin/integrations/google-calendar/disconnect`
  - Desconecta a conta Google (revoga o token na API do Google em modo best-effort e limpa tokens/e-mail no banco), preservando as credenciais BYOK para facilitar reconexão futura.
- `GET /api/v1/admin/integrations/google-calendar/failures`
  - Retorna o histórico de agendamentos que falharam na sincronização com detalhes de erro, dados do agendamento (`start_at`, cliente, serviço, profissional) e número de tentativas.
- `POST /api/v1/admin/integrations/google-calendar/syncs/:appointment_id/retry`
  - Reenfileira manualmente a sincronização de um agendamento específico no Asynq.

---

## 7. 💻 Interface Administrativa no Frontend (Vue 3)

A interface em `frontend/src/views/admin/GoogleCalendarView.vue` (rota `/admin/google-calendar`) foi desenhada com Tailwind CSS e Lucide Icons, oferecendo:
1. **Suporte a `ADMIN_GLOBAL`:** Exibe seletor de estabelecimento (`GET /api/v1/admin/tenants`) com persistência em `sessionStorage` (`gcal_selected_tenant_id`) para sobreviver ao redirecionamento externo OAuth (aceitando também `?tenant_id=` na query string) e envio automático de `?tenant_id=` em todas as chamadas da tela.
2. **Painel de Credenciais BYOK:** Campos para inserção de `Client ID` e `Client Secret` (`<input type="password">` fixo, sem botão de toggle de visualização, com indicação visual quando já existe secret salvo para mantê-lo caso deixado em branco) e botão para copiar com um clique a `Redirect URI` autorizada para inclusão no Google Cloud Console.
3. **Controle de Sessão & Conexão:** Botão de login OAuth ("Conectar com Google" / "Reconectar conta"), tratamento dos parâmetros de retorno (`?status=connected` e `?status=error&reason=...`), indicador visual de status (`Conectado`, `Desconectado`, `Autorização Expirada` ou `Erro`) e opção de desconectar com confirmação.
4. **Seleção de Calendário & Ativação:** Toggle de sincronização automática e dropdown que carrega via API os calendários disponíveis na conta do usuário, com opção de fallback e preservação do calendário primário (`primary`).
5. **Histórico de Falhas & Ação de Retry:** Tabela dinâmica listando falhas pendentes de sincronização com cliente, serviço/profissional, data/hora do agendamento (`item.start_at`), contador de tentativas (`item.attempt_count`), mensagem detalhada de erro (`item.last_error`) e botão para retry instantâneo.

---

## 8. ⚙️ Variáveis de Ambiente e Configurações

| Variável | Padrão | Descrição |
|---|---|---|
| `APP_PUBLIC_URL` | `http://localhost:8080` *(ou `http://localhost:${PORT}`)* | URL pública base da API backend para montagem de callbacks |
| `FRONTEND_URL` | `http://localhost:5173` *(assume `APP_PUBLIC_URL` como fallback quando `APP_ENV=production`)* | URL pública do frontend Vue 3 para onde o callback OAuth redireciona |
| `GOOGLE_OAUTH_REDIRECT_URI` | `${APP_PUBLIC_URL}/api/v1/integrations/google-calendar/callback` | Redirect URI padrão registrada na Google Cloud Console |
| `ENCRYPTION_KEY` | *(64 caracteres hexadecimais = 32 bytes)* | Chave mestra AES-256-GCM para cifrar secrets e tokens em repouso (aceita 64 chars hex para decodificação direta, 32 chars ASCII ou derivação via SHA-256) |
| `JWT_SECRET` | *(string secreta)* | Chave utilizada para assinar tokens JWT e o parâmetro `state` via HMAC-SHA256 |
