package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Role types
type Role string

const (
	RoleAdminGlobal Role = "ADMIN_GLOBAL"
	RoleAdminTenant Role = "ADMIN_TENANT"
	RoleOperator    Role = "OPERATOR"

	// RoleAdmin mantido para compatibilidade legada (mapeado para ADMIN_TENANT)
	RoleAdmin Role = "ADMIN"
)

// AppointmentStatus types
type AppointmentStatus string

const (
	StatusPending   AppointmentStatus = "PENDING"
	StatusConfirmed AppointmentStatus = "CONFIRMED"
	StatusCompleted AppointmentStatus = "COMPLETED"
	StatusCancelled AppointmentStatus = "CANCELLED"
	StatusNoShow    AppointmentStatus = "NO_SHOW"
)

// Domain Errors
var (
	ErrTenantNotFound              = errors.New("estabelecimento não encontrado")
	ErrUserNotFound                = errors.New("usuário não encontrado")
	ErrInvalidCredentials          = errors.New("credenciais inválidas")
	ErrEmailAlreadyExists          = errors.New("o e-mail já está cadastrado")
	ErrSlugAlreadyExists           = errors.New("o identificador (slug) da barbearia/salão já está em uso")
	ErrUnauthorized                = errors.New("acesso não autorizado")
	ErrForbidden                   = errors.New("você não tem permissão para realizar esta ação")
	ErrServiceNotFound             = errors.New("serviço não encontrado")
	ErrProfessionalNotFound        = errors.New("profissional não encontrado")
	ErrCustomerNotFound            = errors.New("cliente não encontrado")
	ErrAppointmentNotFound         = errors.New("agendamento não encontrado")
	ErrSlotAlreadyBooked           = errors.New("este horário já foi reservado por outro cliente. Por favor, escolha outro horário disponível")
	ErrOutsideWorkingHours         = errors.New("o horário selecionado está fora do expediente de atendimento do profissional")
	ErrSlotInBreak                 = errors.New("o horário selecionado coincide com o intervalo do profissional")
	ErrSlotInException             = errors.New("o profissional possui um bloqueio ou folga neste horário")
	ErrInvalidAppointmentTime      = errors.New("horário de agendamento inválido ou no passado")
	ErrProfessionalNotAssigned     = errors.New("o profissional selecionado não executa este serviço")
	ErrCannotManageOtherTenantUser = errors.New("você não tem permissão para gerenciar usuários de outro estabelecimento")
	ErrCannotCreateGlobalAdmin     = errors.New("somente administradores gerais podem cadastrar outros administradores gerais")
	ErrTenantRequired              = errors.New("o estabelecimento é obrigatório para este perfil de usuário")
	ErrPlanNotFound                = errors.New("plano de assinatura não encontrado")
	ErrPlanHasSubscribers          = errors.New("não é possível excluir um plano com estabelecimentos vinculados")
	ErrSubscriptionNotFound        = errors.New("assinatura do estabelecimento não encontrada")
	ErrSubscriptionRequired        = errors.New("assinatura pendente ou inativa. Regularize seu plano para acessar todos os recursos")
	ErrPlanLimitReached            = errors.New("limite de recursos do plano atingido")
	ErrGoogleCalendarNotConfigured = errors.New("credenciais OAuth do Google Calendar não configuradas para este estabelecimento")
	ErrGoogleCalendarNotConnected  = errors.New("conta do Google Calendar não está conectada")
	ErrGoogleCalendarAuthExpired   = errors.New("autorização do Google Calendar expirada ou revogada; reconecte sua conta")
	ErrInvalidOAuthState           = errors.New("estado OAuth inválido ou expirado")
	ErrInvalidCalendarID           = errors.New("identificador de calendário inválido")
)

// PlanBillingCycle periodicidade comercial suportada pelo Asaas
type PlanBillingCycle string

const (
	CycleMonthly    PlanBillingCycle = "MONTHLY"
	CycleQuarterly  PlanBillingCycle = "QUARTERLY"
	CycleSemiannual PlanBillingCycle = "SEMIANNUALLY"
	CycleYearly     PlanBillingCycle = "YEARLY"
)

// SubscriptionStatus status do ciclo de vida da assinatura do estabelecimento
type SubscriptionStatus string

const (
	SubscriptionStatusActive    SubscriptionStatus = "ACTIVE"
	SubscriptionStatusPending   SubscriptionStatus = "PENDING"
	SubscriptionStatusOverdue   SubscriptionStatus = "OVERDUE"
	SubscriptionStatusCancelled SubscriptionStatus = "CANCELLED"
	SubscriptionStatusExpired   SubscriptionStatus = "EXPIRED"
	SubscriptionStatusTrial     SubscriptionStatus = "TRIAL"
)

// SubscriptionOrigin identifica o canal de concessão do contrato de assinatura
type SubscriptionOrigin string

const (
	SubscriptionOriginAsaas    SubscriptionOrigin = "ASAAS"
	SubscriptionOriginManual   SubscriptionOrigin = "MANUAL"
	SubscriptionOriginFreePlan SubscriptionOrigin = "FREE_PLAN"
)

// SubscriptionAuditAction identifica o tipo de ação registrada na auditoria da assinatura
type SubscriptionAuditAction string

const (
	ActionManualGrant      SubscriptionAuditAction = "MANUAL_GRANT"
	ActionFreeRegistration SubscriptionAuditAction = "FREE_REGISTRATION"
	ActionStatusOverride   SubscriptionAuditAction = "STATUS_OVERRIDE"
	ActionPlanChange       SubscriptionAuditAction = "PLAN_CHANGE"
	ActionAutoExpired      SubscriptionAuditAction = "AUTO_EXPIRED"
	ActionAsaasSync        SubscriptionAuditAction = "ASAAS_SYNC"
)

// Plan representa a oferta comercial cadastrada pelo Administrador Geral
type Plan struct {
	ID               uuid.UUID        `gorm:"type:uuid;primaryKey" json:"id"`
	Name             string           `gorm:"type:varchar(150);not null" json:"name"`
	Description      string           `gorm:"type:text" json:"description"`
	Price            float64          `gorm:"type:decimal(10,2);not null" json:"price"`
	BillingCycle     PlanBillingCycle `gorm:"type:varchar(30);default:'MONTHLY';not null" json:"billing_cycle"`
	MaxProfessionals int              `gorm:"default:0" json:"max_professionals"` // 0 = ilimitado
	MaxServices      int              `gorm:"default:0" json:"max_services"`      // 0 = ilimitado
	Features         string           `gorm:"type:text" json:"features"`          // JSON string de benefícios
	IsActive         bool             `gorm:"default:true;index" json:"is_active"`
	IsFree           bool             `gorm:"default:false;index" json:"is_free"` // Indica se é plano gratuito (sem cobrança)
	SortOrder        int              `gorm:"default:0" json:"sort_order"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`

	Subscriptions []Subscription `gorm:"foreignKey:PlanID" json:"subscriptions,omitempty"`
}

// Subscription representa o contrato de assinatura ativo de um Tenant integrado com Asaas ou liberado manualmente
type Subscription struct {
	ID                  uuid.UUID          `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID            uuid.UUID          `gorm:"type:uuid;uniqueIndex;not null" json:"tenant_id"`
	PlanID              uuid.UUID          `gorm:"type:uuid;index;not null" json:"plan_id"`
	AsaasCustomerID     string             `gorm:"type:varchar(100);index" json:"asaas_customer_id"`
	AsaasSubscriptionID string             `gorm:"type:varchar(100);index" json:"asaas_subscription_id"`
	Status              SubscriptionStatus `gorm:"type:varchar(30);default:'PENDING';index;not null" json:"status"`
	BillingCycle        PlanBillingCycle   `gorm:"type:varchar(30);not null" json:"billing_cycle"`
	Price               float64            `gorm:"type:decimal(10,2);not null" json:"price"`
	Origin              SubscriptionOrigin `gorm:"type:varchar(30);default:'ASAAS';index;not null" json:"origin"` // ASAAS, MANUAL, FREE_PLAN
	NextDueDate         *time.Time         `gorm:"index" json:"next_due_date,omitempty"`
	CurrentPeriodEnd    *time.Time         `gorm:"index" json:"current_period_end,omitempty"`
	PaymentMethod       string             `gorm:"type:varchar(30);default:'UNDEFINED'" json:"payment_method"`
	PaymentURL          string             `gorm:"type:text" json:"payment_url,omitempty"`
	ManualGrantReason   string             `gorm:"type:text" json:"manual_grant_reason,omitempty"`
	GrantedByUserID     *uuid.UUID         `gorm:"type:uuid;index" json:"granted_by_user_id,omitempty"`
	CreatedAt           time.Time          `json:"created_at"`
	UpdatedAt           time.Time          `json:"updated_at"`

	Tenant        *Tenant                 `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
	Plan          *Plan                   `gorm:"foreignKey:PlanID" json:"plan,omitempty"`
	GrantedByUser *User                   `gorm:"foreignKey:GrantedByUserID" json:"granted_by_user,omitempty"`
	Invoices      []SubscriptionInvoice   `gorm:"foreignKey:SubscriptionID" json:"invoices,omitempty"`
	AuditLogs     []SubscriptionAuditLog  `gorm:"foreignKey:SubscriptionID" json:"audit_logs,omitempty"`
}

// SubscriptionAuditLog registra todas as operações manuais e transições de estado para auditoria
type SubscriptionAuditLog struct {
	ID             uuid.UUID               `gorm:"type:uuid;primaryKey" json:"id"`
	SubscriptionID uuid.UUID               `gorm:"type:uuid;index;not null" json:"subscription_id"`
	TenantID       uuid.UUID               `gorm:"type:uuid;index;not null" json:"tenant_id"`
	PlanID         uuid.UUID               `gorm:"type:uuid;index;not null" json:"plan_id"`
	Action         SubscriptionAuditAction `gorm:"type:varchar(50);not null" json:"action"`
	PreviousStatus SubscriptionStatus      `gorm:"type:varchar(30)" json:"previous_status"`
	NewStatus      SubscriptionStatus      `gorm:"type:varchar(30);not null" json:"new_status"`
	PerformedByID  *uuid.UUID              `gorm:"type:uuid;index" json:"performed_by_id,omitempty"`
	Reason         string                  `gorm:"type:text" json:"reason"`
	ExpiresAt      *time.Time              `json:"expires_at,omitempty"`
	CreatedAt      time.Time               `gorm:"index" json:"created_at"`

	PerformedBy *User `gorm:"foreignKey:PerformedByID" json:"performed_by,omitempty"`
	Plan        *Plan `gorm:"foreignKey:PlanID" json:"plan,omitempty"`
}

// SubscriptionInvoice histórico de faturas e cobranças geradas no Asaas
type SubscriptionInvoice struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID       uuid.UUID `gorm:"type:uuid;index;not null" json:"tenant_id"`
	SubscriptionID uuid.UUID `gorm:"type:uuid;index;not null" json:"subscription_id"`
	AsaasPaymentID string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"asaas_payment_id"`
	Status         string    `gorm:"type:varchar(30);not null" json:"status"` // PENDING, RECEIVED, CONFIRMED, OVERDUE
	Value          float64   `gorm:"type:decimal(10,2);not null" json:"value"`
	NetValue       float64   `gorm:"type:decimal(10,2)" json:"net_value"`
	BillingType    string    `gorm:"type:varchar(30)" json:"billing_type"`
	DueDate        time.Time `json:"due_date"`
	PaymentDate    *time.Time `json:"payment_date,omitempty"`
	InvoiceURL     string    `gorm:"type:text" json:"invoice_url"`
	BankSlipURL    string    `gorm:"type:text" json:"bank_slip_url,omitempty"`
	PixQRCodeURL   string    `gorm:"type:text" json:"pix_qr_code_url,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Tenant representa a barbearia ou salão de beleza (conta isolada)
type Tenant struct {
	ID                  uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Slug                string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"slug"`
	Name                string    `gorm:"type:varchar(150);not null" json:"name"`
	Document            string    `gorm:"type:varchar(30)" json:"document"`
	Phone               string    `gorm:"type:varchar(30)" json:"phone"`
	Email               string    `gorm:"type:varchar(150)" json:"email"`
	Address             string    `gorm:"type:varchar(255)" json:"address"`
	City                string    `gorm:"type:varchar(100)" json:"city"`
	State               string    `gorm:"type:varchar(2)" json:"state"`
	LogoURL             string    `gorm:"type:text" json:"logo_url"`
	PrimaryColor        string    `gorm:"type:varchar(20);default:'#10b981'" json:"primary_color"`
	SlotIntervalMinutes int       `gorm:"default:30" json:"slot_interval_minutes"`
	IsActive            bool      `gorm:"default:true" json:"is_active"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`

	Users         []User                `gorm:"foreignKey:TenantID" json:"users,omitempty"`
	Professionals []Professional        `gorm:"foreignKey:TenantID" json:"professionals,omitempty"`
	Services      []Service             `gorm:"foreignKey:TenantID" json:"services,omitempty"`
	Subscription         *Subscription               `gorm:"foreignKey:TenantID" json:"subscription,omitempty"`
	WhatsAppConfig       *TenantWhatsAppConfig       `gorm:"foreignKey:TenantID" json:"whatsapp_config,omitempty"`
	GoogleCalendarConfig *TenantGoogleCalendarConfig `gorm:"foreignKey:TenantID" json:"google_calendar_config,omitempty"`
}

// User representa os operadores, administradores de tenant ou administradores gerais
type User struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID     *uuid.UUID `gorm:"type:uuid;index" json:"tenant_id,omitempty"` // Nulo para ADMIN_GLOBAL
	Name         string     `gorm:"type:varchar(150);not null" json:"name"`
	Email        string     `gorm:"type:varchar(150);uniqueIndex;not null" json:"email"`
	PasswordHash string     `gorm:"type:varchar(255);not null" json:"-"`
	Role         Role       `gorm:"type:varchar(30);default:'ADMIN_TENANT'" json:"role"`
	IsActive     bool       `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	Tenant *Tenant `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
}

// Professional representa o barbeiro, cabeleireiro, manicure, etc.
type Professional struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID    uuid.UUID `gorm:"type:uuid;index;not null" json:"tenant_id"`
	Name        string    `gorm:"type:varchar(150);not null" json:"name"`
	Email       string    `gorm:"type:varchar(150)" json:"email"`
	Phone       string    `gorm:"type:varchar(30)" json:"phone"`
	Title       string    `gorm:"type:varchar(100)" json:"title"`       // Ex: Barbeiro Master, Colorista
	Specialty   string    `gorm:"type:varchar(150)" json:"specialty"`   // Ex: Cortes degradê e barba navalhada
	Bio         string    `gorm:"type:text" json:"bio"`
	AvatarURL   string    `gorm:"type:text" json:"avatar_url"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Services     []Service               `gorm:"many2many:professional_services;" json:"services,omitempty"`
	WorkingHours []WorkingHour           `gorm:"foreignKey:ProfessionalID" json:"working_hours,omitempty"`
	Exceptions   []AvailabilityException `gorm:"foreignKey:ProfessionalID" json:"exceptions,omitempty"`
}

// Service representa o serviço prestado (Corte, Barba, Tratamento)
type Service struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID        uuid.UUID `gorm:"type:uuid;index;not null" json:"tenant_id"`
	Name            string    `gorm:"type:varchar(150);not null" json:"name"`
	Description     string    `gorm:"type:text" json:"description"`
	DurationMinutes int       `gorm:"not null" json:"duration_minutes"`
	Price           float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	Color           string    `gorm:"type:varchar(20);default:'#3b82f6'" json:"color"`
	IsActive        bool      `gorm:"default:true" json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Professionals []Professional `gorm:"many2many:professional_services;" json:"professionals,omitempty"`
}

// ProfessionalService tabela de junção muitos-para-muitos
type ProfessionalService struct {
	TenantID       uuid.UUID `gorm:"type:uuid;index;not null" json:"tenant_id"`
	ProfessionalID uuid.UUID `gorm:"type:uuid;primaryKey" json:"professional_id"`
	ServiceID      uuid.UUID `gorm:"type:uuid;primaryKey" json:"service_id"`
}

// WorkingHour horários regulares de trabalho de um profissional por dia da semana
// DayOfWeek: 0 = Domingo, 1 = Segunda, 2 = Terça, ..., 6 = Sábado
type WorkingHour struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID       uuid.UUID `gorm:"type:uuid;index;not null" json:"tenant_id"`
	ProfessionalID uuid.UUID `gorm:"type:uuid;index;not null" json:"professional_id"`
	DayOfWeek      int       `gorm:"not null" json:"day_of_week"` // 0 a 6
	StartTime      string    `gorm:"type:varchar(5);not null" json:"start_time"` // "08:00"
	EndTime        string    `gorm:"type:varchar(5);not null" json:"end_time"`   // "18:00"
	BreakStart     string    `gorm:"type:varchar(5)" json:"break_start"`         // "12:00"
	BreakEnd       string    `gorm:"type:varchar(5)" json:"break_end"`           // "13:00"
	IsActive       bool      `gorm:"default:true" json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// AvailabilityException bloqueios pontuais, feriados, atestados, folgas
type AvailabilityException struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID       uuid.UUID `gorm:"type:uuid;index;not null" json:"tenant_id"`
	ProfessionalID uuid.UUID `gorm:"type:uuid;index;not null" json:"professional_id"`
	Date           string    `gorm:"type:varchar(10);not null" json:"date"` // "YYYY-MM-DD"
	StartTime      string    `gorm:"type:varchar(5)" json:"start_time"`     // "14:00"
	EndTime        string    `gorm:"type:varchar(5)" json:"end_time"`       // "16:00"
	Reason         string    `gorm:"type:varchar(200)" json:"reason"`
	IsFullDay      bool      `gorm:"default:false" json:"is_full_day"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Customer representa o cliente que agenda serviços
type Customer struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID    uuid.UUID `gorm:"type:uuid;index;not null" json:"tenant_id"`
	Name        string    `gorm:"type:varchar(150);not null" json:"name"`
	Phone       string    `gorm:"type:varchar(30);index;not null" json:"phone"`
	Email       string    `gorm:"type:varchar(150);index" json:"email"`
	Notes       string    `gorm:"type:text" json:"notes"`
	TotalVisits int       `gorm:"default:0" json:"total_visits"`
	TotalSpent  float64   `gorm:"type:decimal(10,2);default:0" json:"total_spent"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Appointment representa o agendamento de um atendimento
type Appointment struct {
	ID                 uuid.UUID         `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID           uuid.UUID         `gorm:"type:uuid;index;not null" json:"tenant_id"`
	ProfessionalID     uuid.UUID         `gorm:"type:uuid;index;not null" json:"professional_id"`
	ServiceID          uuid.UUID         `gorm:"type:uuid;index;not null" json:"service_id"`
	CustomerID         uuid.UUID         `gorm:"type:uuid;index;not null" json:"customer_id"`
	StartAt            time.Time         `gorm:"index;not null" json:"start_at"`
	EndAt              time.Time         `gorm:"index;not null" json:"end_at"`
	DurationMinutes    int               `gorm:"not null" json:"duration_minutes"`
	TotalPrice         float64           `gorm:"type:decimal(10,2);not null" json:"total_price"`
	Status             AppointmentStatus `gorm:"type:varchar(30);default:'CONFIRMED';index;not null" json:"status"`
	Notes              string            `gorm:"type:text" json:"notes"`
	CancellationReason string            `gorm:"type:text" json:"cancellation_reason"`
	CreatedAt          time.Time         `json:"created_at"`
	UpdatedAt          time.Time         `json:"updated_at"`

	Professional *Professional `gorm:"foreignKey:ProfessionalID" json:"professional,omitempty"`
	Service      *Service      `gorm:"foreignKey:ServiceID" json:"service,omitempty"`
	Customer     *Customer     `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
}

// AppointmentStatusHistory histórico e auditoria de mudanças de status
type AppointmentStatusHistory struct {
	ID            uuid.UUID         `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID      uuid.UUID         `gorm:"type:uuid;index;not null" json:"tenant_id"`
	AppointmentID uuid.UUID         `gorm:"type:uuid;index;not null" json:"appointment_id"`
	OldStatus     AppointmentStatus `gorm:"type:varchar(30)" json:"old_status"`
	NewStatus     AppointmentStatus `gorm:"type:varchar(30);not null" json:"new_status"`
	ChangedBy     string            `gorm:"type:varchar(150)" json:"changed_by"`
	Reason        string            `gorm:"type:text" json:"reason"`
	CreatedAt     time.Time         `json:"created_at"`
}

// AuditLog log geral de auditoria para ações no sistema
type AuditLog struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID  uuid.UUID `gorm:"type:uuid;index;not null" json:"tenant_id"`
	UserID    *uuid.UUID `gorm:"type:uuid" json:"user_id,omitempty"`
	Action    string    `gorm:"type:varchar(100);not null" json:"action"`
	Entity    string    `gorm:"type:varchar(100);not null" json:"entity"`
	EntityID  string    `gorm:"type:varchar(100)" json:"entity_id"`
	Details   string    `gorm:"type:text" json:"details"`
	IPAddress string    `gorm:"type:varchar(50)" json:"ip_address"`
	CreatedAt time.Time `json:"created_at"`
}

// =============================================================
// WHATSAPP (WUZAPI) & ATENDIMENTO COM IA
// =============================================================

type WhatsAppConnectionStatus string

const (
	WhatsAppStatusDisconnected WhatsAppConnectionStatus = "DISCONNECTED"
	WhatsAppStatusConnecting   WhatsAppConnectionStatus = "CONNECTING"
	WhatsAppStatusQRCode       WhatsAppConnectionStatus = "QRCODE"
	WhatsAppStatusConnected    WhatsAppConnectionStatus = "CONNECTED"
	WhatsAppStatusLoggedOut    WhatsAppConnectionStatus = "LOGGED_OUT"
)

type AIProviderType string

const (
	AIProviderGemini AIProviderType = "GEMINI"
	AIProviderOpenAI AIProviderType = "OPENAI"
)

// TenantWhatsAppConfig armazena a instância WUZAPI, credenciais de IA e ritmo humanizado
type TenantWhatsAppConfig struct {
	ID                     uuid.UUID                `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID               uuid.UUID                `gorm:"type:uuid;uniqueIndex;not null" json:"tenant_id"`
	InstanceName           string                   `gorm:"type:varchar(100);uniqueIndex;not null" json:"instance_name"`
	InstanceToken          string                   `gorm:"type:varchar(255);not null" json:"-"` // Token WUZAPI (nunca exposto em JSON)
	PhoneNumber            string                   `gorm:"type:varchar(30)" json:"phone_number"`
	Status                 WhatsAppConnectionStatus `gorm:"type:varchar(30);default:'DISCONNECTED';index;not null" json:"status"`
	QRCodeBase64           string                   `gorm:"type:text" json:"qr_code_base64,omitempty"`
	QRCodeExpiresAt        *time.Time               `json:"qr_code_expires_at,omitempty"`

	// Configuração do Agente de IA
	IsAIEnabled            bool                     `gorm:"column:is_ai_enabled;default:false" json:"is_ai_enabled"`
	AIProvider             AIProviderType           `gorm:"column:ai_provider;type:varchar(20);default:'GEMINI';not null" json:"ai_provider"`
	AIModel                string                   `gorm:"column:ai_model;type:varchar(50);default:'gemini-2.5-flash';not null" json:"ai_model"`
	GeminiAPIKeyEncrypted   string                   `gorm:"column:gemini_api_key_encrypted;type:text" json:"-"` // Criptografado com AES-256-GCM
	OpenAIAPIKeyEncrypted   string                   `gorm:"column:open_ai_api_key_encrypted;type:text" json:"-"` // Criptografado com AES-256-GCM
	SystemPromptCustom     string                   `gorm:"type:text" json:"system_prompt_custom"`

	// Parâmetros de Ritmo Humanizado
	HumanizedMinDelaySec   int                      `gorm:"default:2" json:"humanized_min_delay_sec"`
	HumanizedMaxDelaySec   int                      `gorm:"default:5" json:"humanized_max_delay_sec"`
	TypingSpeedCharsSec    int                      `gorm:"default:35" json:"typing_speed_chars_sec"`
	DebounceWindowSec      int                      `gorm:"default:4" json:"debounce_window_sec"`

	CreatedAt              time.Time                `json:"created_at"`
	UpdatedAt              time.Time                `json:"updated_at"`

	Tenant                 *Tenant                  `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
}

// WhatsAppConversation sessão de chat e histórico com um cliente
type WhatsAppConversation struct {
	ID            uuid.UUID         `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID      uuid.UUID         `gorm:"type:uuid;index;not null" json:"tenant_id"`
	CustomerPhone string            `gorm:"type:varchar(30);index;not null" json:"customer_phone"`
	CustomerName  string            `gorm:"type:varchar(150)" json:"customer_name"`
	CustomerID    *uuid.UUID        `gorm:"type:uuid;index" json:"customer_id,omitempty"`
	LastMessageAt time.Time         `gorm:"index" json:"last_message_at"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`

	Messages      []WhatsAppMessage `gorm:"foreignKey:ConversationID" json:"messages,omitempty"`
	Customer      *Customer         `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
}

// WhatsAppMessage mensagens individuais para histórico e contexto da IA
type WhatsAppMessage struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	ConversationID uuid.UUID `gorm:"type:uuid;index;not null" json:"conversation_id"`
	TenantID       uuid.UUID `gorm:"type:uuid;index;not null" json:"tenant_id"`
	Sender         string    `gorm:"type:varchar(20);not null" json:"sender"` // "customer", "assistant", "human"
	Role           string    `gorm:"type:varchar(20);not null" json:"role"`   // "user", "assistant", "system", "tool"
	Body           string    `gorm:"type:text;not null" json:"body"`
	WuzapiMsgID    string    `gorm:"type:varchar(100);index" json:"wuzapi_msg_id,omitempty"`
	CreatedAt      time.Time `gorm:"index;not null" json:"created_at"`
}

// -------------------------------------------------------------
// INTEGRAÇÃO GOOGLE CALENDAR (OAUTH 2.0 MULTI-TENANT BYOK)
// -------------------------------------------------------------

type GoogleCalendarConnectionStatus string

const (
	GoogleCalendarStatusDisconnected GoogleCalendarConnectionStatus = "DISCONNECTED"
	GoogleCalendarStatusConnected    GoogleCalendarConnectionStatus = "CONNECTED"
	GoogleCalendarStatusExpired      GoogleCalendarConnectionStatus = "EXPIRED"
	GoogleCalendarStatusError        GoogleCalendarConnectionStatus = "ERROR"
)

type CalendarSyncProvider string

const (
	CalendarProviderGoogle CalendarSyncProvider = "GOOGLE_CALENDAR"
)

type CalendarSyncStatus string

const (
	CalendarSyncStatusPending CalendarSyncStatus = "PENDING"
	CalendarSyncStatusSynced  CalendarSyncStatus = "SYNCED"
	CalendarSyncStatusFailed  CalendarSyncStatus = "FAILED"
	CalendarSyncStatusDeleted CalendarSyncStatus = "DELETED"
)

type CalendarSyncAction string

const (
	CalendarSyncActionCreate CalendarSyncAction = "CREATE"
	CalendarSyncActionUpdate CalendarSyncAction = "UPDATE"
	CalendarSyncActionDelete CalendarSyncAction = "DELETE"
)

// TenantGoogleCalendarConfig armazena credenciais OAuth BYOK e sessão Google Calendar de cada Tenant
type TenantGoogleCalendarConfig struct {
	ID                          uuid.UUID                      `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID                    uuid.UUID                      `gorm:"type:uuid;uniqueIndex;not null" json:"tenant_id"`
	IsEnabled                   bool                           `gorm:"default:false" json:"is_enabled"`
	Status                      GoogleCalendarConnectionStatus `gorm:"type:varchar(30);default:'DISCONNECTED';index;not null" json:"status"`
	GoogleClientID              string                         `gorm:"type:varchar(255)" json:"google_client_id"`
	GoogleClientSecretEncrypted string                         `gorm:"type:text" json:"-"`
	GoogleAccountEmail          string                         `gorm:"type:varchar(150)" json:"google_account_email"`
	AccessTokenEncrypted        string                         `gorm:"type:text" json:"-"`
	RefreshTokenEncrypted       string                         `gorm:"type:text" json:"-"`
	TokenExpiresAt              *time.Time                     `json:"token_expires_at,omitempty"`
	CalendarID                  string                         `gorm:"type:varchar(255);default:'primary'" json:"calendar_id"`
	CalendarSummary             string                         `gorm:"type:varchar(255)" json:"calendar_summary"`
	LastSyncAt                  *time.Time                     `json:"last_sync_at,omitempty"`
	LastError                   string                         `gorm:"type:text" json:"last_error"`
	CreatedAt                   time.Time                      `json:"created_at"`
	UpdatedAt                   time.Time                      `json:"updated_at"`

	Tenant *Tenant `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
}

// AppointmentCalendarSync mantém o vínculo idempotente entre agendamento local e evento externo
type AppointmentCalendarSync struct {
	ID                 uuid.UUID            `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID           uuid.UUID            `gorm:"type:uuid;index;not null;uniqueIndex:idx_apt_cal_sync_unique" json:"tenant_id"`
	AppointmentID      uuid.UUID            `gorm:"type:uuid;index;not null;uniqueIndex:idx_apt_cal_sync_unique" json:"appointment_id"`
	Provider           CalendarSyncProvider `gorm:"type:varchar(30);default:'GOOGLE_CALENDAR';not null;uniqueIndex:idx_apt_cal_sync_unique" json:"provider"`
	ExternalCalendarID string               `gorm:"type:varchar(255)" json:"external_calendar_id"`
	ExternalEventID    string               `gorm:"type:varchar(255);index" json:"external_event_id"`
	SyncStatus         CalendarSyncStatus   `gorm:"type:varchar(20);default:'PENDING';index;not null" json:"sync_status"`
	LastAction         CalendarSyncAction   `gorm:"type:varchar(20)" json:"last_action"`
	AttemptCount       int                  `gorm:"default:0" json:"attempt_count"`
	LastError          string               `gorm:"type:text" json:"last_error"`
	LastSyncedAt       *time.Time           `json:"last_synced_at,omitempty"`
	CreatedAt          time.Time            `json:"created_at"`
	UpdatedAt          time.Time            `json:"updated_at"`

	Appointment *Appointment `gorm:"foreignKey:AppointmentID" json:"appointment,omitempty"`
}

