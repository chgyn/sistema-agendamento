package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// -------------------------------------------------------------
// DTOs (REQUEST / RESPONSE)
// -------------------------------------------------------------

type CreatePlanDTO struct {
	Name             string           `json:"name" binding:"required,min=3,max=150"`
	Description      string           `json:"description"`
	Price            float64          `json:"price" binding:"gte=0"`
	BillingCycle     PlanBillingCycle `json:"billing_cycle" binding:"omitempty,oneof=MONTHLY QUARTERLY SEMIANNUALLY YEARLY"`
	MaxProfessionals int              `json:"max_professionals" binding:"gte=0"`
	MaxServices      int              `json:"max_services" binding:"gte=0"`
	Features         string           `json:"features"`
	SortOrder        int              `json:"sort_order"`
	IsActive         *bool            `json:"is_active"`
	IsFree           bool             `json:"is_free"`
}

type UpdatePlanDTO struct {
	Name             string           `json:"name" binding:"required,min=3,max=150"`
	Description      string           `json:"description"`
	Price            float64          `json:"price" binding:"gte=0"`
	BillingCycle     PlanBillingCycle `json:"billing_cycle" binding:"omitempty,oneof=MONTHLY QUARTERLY SEMIANNUALLY YEARLY"`
	MaxProfessionals int              `json:"max_professionals" binding:"gte=0"`
	MaxServices      int              `json:"max_services" binding:"gte=0"`
	Features         string           `json:"features"`
	SortOrder        int              `json:"sort_order"`
	IsActive         *bool            `json:"is_active"`
	IsFree           bool             `json:"is_free"`
}

type TogglePlanStatusDTO struct {
	IsActive bool `json:"is_active"`
}

type RegisterTenantWithPlanDTO struct {
	PlanID     uuid.UUID `json:"plan_id" binding:"required"`
	TenantName string    `json:"tenant_name" binding:"required"`
	Slug       string    `json:"slug" binding:"required"`
	Document   string    `json:"document"`
	Phone      string    `json:"phone" binding:"required"`
	City       string    `json:"city"`
	State      string    `json:"state"`
	AdminName  string    `json:"admin_name" binding:"required"`
	AdminEmail string    `json:"admin_email" binding:"required,email"`
	Password   string    `json:"password" binding:"required,min=6"`
}

type OverrideSubscriptionStatusDTO struct {
	Status SubscriptionStatus `json:"status" binding:"required,oneof=ACTIVE PENDING OVERDUE CANCELLED EXPIRED TRIAL"`
	Reason string             `json:"reason"`
}

type GrantManualSubscriptionDTO struct {
	PlanID    uuid.UUID  `json:"plan_id" binding:"required"`
	ExpiresAt *time.Time `json:"expires_at"`
	Reason    string     `json:"reason" binding:"required,min=3,max=500"`
}

// -------------------------------------------------------------
// REPOSITORY INTERFACES (PORTS)
// -------------------------------------------------------------

type PlanRepository interface {
	GetPlanByID(ctx context.Context, id uuid.UUID) (*Plan, error)
	ListPlans(ctx context.Context, search string, onlyActive *bool) ([]Plan, error)
	CreatePlan(ctx context.Context, plan *Plan) error
	UpdatePlan(ctx context.Context, plan *Plan) error
	UpdatePlanStatus(ctx context.Context, planID uuid.UUID, isActive bool) error
	DeletePlan(ctx context.Context, planID uuid.UUID) error
}

type SubscriptionRepository interface {
	GetSubscriptionByID(ctx context.Context, id uuid.UUID) (*Subscription, error)
	GetSubscriptionByTenantID(ctx context.Context, tenantID uuid.UUID) (*Subscription, error)
	GetSubscriptionByAsaasID(ctx context.Context, asaasSubID string) (*Subscription, error)
	CreateSubscription(ctx context.Context, sub *Subscription) error
	UpdateSubscription(ctx context.Context, sub *Subscription) error
	UpdateSubscriptionStatus(ctx context.Context, subID uuid.UUID, status SubscriptionStatus) error
	ListAllSubscriptions(ctx context.Context, status string, search string) ([]Subscription, error)
	SaveSubscriptionInvoice(ctx context.Context, invoice *SubscriptionInvoice) error
	GetSubscriptionInvoices(ctx context.Context, subscriptionID uuid.UUID) ([]SubscriptionInvoice, error)
	CreateSubscriptionAuditLog(ctx context.Context, log *SubscriptionAuditLog) error
	ListSubscriptionAuditLogs(ctx context.Context, subscriptionID uuid.UUID) ([]SubscriptionAuditLog, error)
	CheckAndExpireSubscriptions(ctx context.Context) (int64, error)
}

// -------------------------------------------------------------
// ASAAS INTEGRATION INTERFACE (PORT)
// -------------------------------------------------------------

type AsaasCustomerRequest struct {
	Name                 string `json:"name"`
	Email                string `json:"email"`
	Phone                string `json:"phone,omitempty"`
	MobilePhone          string `json:"mobilePhone,omitempty"`
	CpfCnpj              string `json:"cpfCnpj,omitempty"`
	ExternalReference    string `json:"externalReference,omitempty"`
	NotificationDisabled bool   `json:"notificationDisabled,omitempty"`
}

type AsaasCustomerResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	CpfCnpj   string `json:"cpfCnpj"`
	Deleted   bool   `json:"deleted"`
}

type AsaasSubscriptionRequest struct {
	Customer          string   `json:"customer"`
	BillingType       string   `json:"billingType"` // UNDEFINED, BOLETO, CREDIT_CARD, PIX
	Value             float64  `json:"value"`
	NextDueDate       string   `json:"nextDueDate"` // YYYY-MM-DD
	Cycle             string   `json:"cycle"`       // MONTHLY, QUARTERLY, SEMIANNUALLY, YEARLY
	Description       string   `json:"description,omitempty"`
	ExternalReference string   `json:"externalReference,omitempty"`
}

type AsaasSubscriptionResponse struct {
	ID          string  `json:"id"`
	Customer    string  `json:"customer"`
	Value       float64 `json:"value"`
	NextDueDate string  `json:"nextDueDate"`
	Cycle       string  `json:"cycle"`
	Status      string  `json:"status"` // ACTIVE, INACTIVE, EXPIRED
	BillingType string  `json:"billingType"`
	Description string  `json:"description"`
	BankSlipURL string  `json:"bankSlipUrl"`
	InvoiceURL  string  `json:"paymentLink"`
}

type AsaasPaymentResponse struct {
	ID             string    `json:"id"`
	Customer       string    `json:"customer"`
	Subscription   string    `json:"subscription"`
	Value          float64   `json:"value"`
	NetValue       float64   `json:"netValue"`
	BillingType    string    `json:"billingType"`
	Status         string    `json:"status"` // PENDING, RECEIVED, CONFIRMED, OVERDUE, REFUNDED
	DueDate        string    `json:"dueDate"`
	PaymentDate    *string   `json:"paymentDate"`
	InvoiceURL     string    `json:"invoiceUrl"`
	BankSlipURL    string    `json:"bankSlipUrl"`
	InvoiceNumber  string    `json:"invoiceNumber"`
}

type AsaasPaymentListResponse struct {
	Data       []AsaasPaymentResponse `json:"data"`
	HasMore    bool                   `json:"hasMore"`
	TotalCount int                    `json:"totalCount"`
}

type AsaasProvider interface {
	CreateCustomer(ctx context.Context, req AsaasCustomerRequest) (*AsaasCustomerResponse, error)
	CreateSubscription(ctx context.Context, req AsaasSubscriptionRequest) (*AsaasSubscriptionResponse, error)
	GetSubscription(ctx context.Context, asaasSubID string) (*AsaasSubscriptionResponse, error)
	CancelSubscription(ctx context.Context, asaasSubID string) error
	GetSubscriptionPayments(ctx context.Context, asaasSubID string) ([]AsaasPaymentResponse, error)
}

// -------------------------------------------------------------
// WHATSAPP & IA DTOs
// -------------------------------------------------------------

type WhatsAppStatusResponseDTO struct {
	Status          WhatsAppConnectionStatus `json:"status"`
	PhoneNumber     string                   `json:"phone_number"`
	IsConnected     bool                     `json:"is_connected"`
	IsLoggedIn      bool                     `json:"is_logged_in"`
	HasQRCode       bool                     `json:"has_qr_code"`
	QRCodeBase64    string                   `json:"qr_code_base64,omitempty"`
	QRCodeExpiresAt *time.Time               `json:"qr_code_expires_at,omitempty"`
	InstanceName    string                   `json:"instance_name"`
}

type QRCodeResponseDTO struct {
	QRCodeBase64 string                   `json:"qr_code_base64"`
	Status       WhatsAppConnectionStatus `json:"status"`
}

type AIConfigResponseDTO struct {
	IsAIEnabled          bool           `json:"is_ai_enabled"`
	AIProvider           AIProviderType `json:"ai_provider"`
	AIModel              string         `json:"ai_model"`
	HasGeminiAPIKey      bool           `json:"has_gemini_api_key"`
	HasOpenAIAPIKey      bool           `json:"has_openai_api_key"`
	SystemPromptCustom   string         `json:"system_prompt_custom"`
	HumanizedMinDelaySec int            `json:"humanized_min_delay_sec"`
	HumanizedMaxDelaySec int            `json:"humanized_max_delay_sec"`
	TypingSpeedCharsSec  int            `json:"typing_speed_chars_sec"`
	DebounceWindowSec    int            `json:"debounce_window_sec"`
}

type UpdateAIConfigDTO struct {
	IsAIEnabled          bool           `json:"is_ai_enabled"`
	AIProvider           AIProviderType `json:"ai_provider" binding:"required,oneof=GEMINI OPENAI"`
	AIModel              string         `json:"ai_model" binding:"required"`
	GeminiAPIKey         *string        `json:"gemini_api_key,omitempty"`
	OpenAIAPIKey         *string        `json:"openai_api_key,omitempty"`
	SystemPromptCustom   string         `json:"system_prompt_custom"`
	HumanizedMinDelaySec int            `json:"humanized_min_delay_sec" binding:"min=1,max=10"`
	HumanizedMaxDelaySec int            `json:"humanized_max_delay_sec" binding:"min=1,max=15"`
	TypingSpeedCharsSec  int            `json:"typing_speed_chars_sec" binding:"min=10,max=100"`
	DebounceWindowSec    int            `json:"debounce_window_sec" binding:"min=1,max=10"`
}

// Wuzapi Webhook Payload
type WuzapiWebhookPayload struct {
	Type  string             `json:"type"`  // "Message", "ReadReceipt", "ChatPresence"
	Token string             `json:"token"` // Token da instância
	Event WuzapiMessageEvent `json:"event"`
}

type WuzapiMessageEvent struct {
	Info struct {
		ID        string `json:"Id"`
		PushName  string `json:"PushName"`
		Timestamp string `json:"Timestamp"`
		Source    struct {
			Sender   string `json:"Sender"`
			Chat     string `json:"Chat"`
			IsFromMe bool   `json:"IsFromMe"`
			IsGroup  bool   `json:"IsGroup"`
		} `json:"Source"`
	} `json:"Info"`
	Message struct {
		Conversation        string `json:"conversation"`
		ExtendedTextMessage struct {
			Text string `json:"text"`
		} `json:"extendedTextMessage"`
	} `json:"Message"`
}

// -------------------------------------------------------------
// WHATSAPP REPOSITORY INTERFACE (PORT)
// -------------------------------------------------------------

type WhatsAppRepository interface {
	GetWhatsAppConfigByTenantID(ctx context.Context, tenantID uuid.UUID) (*TenantWhatsAppConfig, error)
	GetWhatsAppConfigByInstanceToken(ctx context.Context, token string) (*TenantWhatsAppConfig, error)
	UpsertWhatsAppConfig(ctx context.Context, config *TenantWhatsAppConfig) error
	UpdateWhatsAppStatus(ctx context.Context, tenantID uuid.UUID, status WhatsAppConnectionStatus, phone string) error
	UpdateQRCode(ctx context.Context, tenantID uuid.UUID, qrCode string, expiresAt *time.Time) error
	GetOrCreateConversation(ctx context.Context, tenantID uuid.UUID, customerPhone, customerName string) (*WhatsAppConversation, error)
	SaveWhatsAppMessage(ctx context.Context, msg *WhatsAppMessage) error
	GetRecentMessages(ctx context.Context, conversationID uuid.UUID, limit int) ([]WhatsAppMessage, error)
}

// -------------------------------------------------------------
// DASHBOARD ANALYTICS DTOs (SAAS FIGMA DASHBOARD)
// -------------------------------------------------------------

type TimeSeriesPoint struct {
	Label        string  `json:"label"`        // Ex: "08:00", "10:00", "12:00"
	Appointments int     `json:"appointments"` // Volume de agendamentos
	Revenue      float64 `json:"revenue"`      // Faturamento no intervalo
}

type StatusDistribution struct {
	Status     string  `json:"status"`     // Ex: "CONFIRMED", "COMPLETED", "CANCELLED"
	Label      string  `json:"label"`      // Ex: "Confirmados", "Concluídos", "Cancelados"
	Count      int     `json:"count"`      // Quantidade absoluta
	Percentage float64 `json:"percentage"` // Ex: 75.5%
	Color      string  `json:"color"`      // Hexadecimal (#4880FF, #FEC53D, #FF6647)
}

type TopServiceItem struct {
	ServiceID     uuid.UUID `json:"service_id"`
	ServiceName   string    `json:"service_name"`
	Price         float64   `json:"price"`
	BookingsCount int       `json:"bookings_count"`
	Rating        float64   `json:"rating"` // Ex: 5.0
}

type DashboardAnalyticsResponse struct {
	KPIs struct {
		TodayAppointmentsCount int     `json:"today_appointments_count"`
		ConfirmedCount         int     `json:"confirmed_count"`
		CompletedCount         int     `json:"completed_count"`
		PendingCount           int     `json:"pending_count"`
		TodayRevenue           float64 `json:"today_revenue"`
		TotalCustomersCount    int64   `json:"total_customers_count"`
		ActiveProfessionals    int64   `json:"active_professionals_count"`
	} `json:"kpis"`
	ReportsChart       []TimeSeriesPoint    `json:"reports_chart"`
	StatusDistribution []StatusDistribution `json:"status_distribution"`
	TopServices        []TopServiceItem     `json:"top_services"`
	RecentAppointments []Appointment        `json:"recent_appointments"`
}

// -------------------------------------------------------------
// GOOGLE CALENDAR INTEGRATION DTOs & PORTS
// -------------------------------------------------------------

type GoogleCalendarConfigResponseDTO struct {
	GoogleClientID     string                         `json:"google_client_id"`
	HasClientSecret    bool                           `json:"has_client_secret"`
	HasCredentials     bool                           `json:"has_credentials"`
	RedirectURI        string                         `json:"redirect_uri"`
	IsEnabled          bool                           `json:"is_enabled"`
	Status             GoogleCalendarConnectionStatus `json:"status"`
	GoogleAccountEmail string                         `json:"google_account_email"`
	CalendarID         string                         `json:"calendar_id"`
	CalendarSummary    string                         `json:"calendar_summary"`
	LastSyncAt         *time.Time                     `json:"last_sync_at,omitempty"`
	LastError          string                         `json:"last_error"`
	FailedSyncsCount   int64                          `json:"failed_syncs_count"`
}

type UpdateGoogleCalendarSettingsDTO struct {
	IsEnabled          *bool   `json:"is_enabled"`
	CalendarID         *string `json:"calendar_id"`
	CalendarSummary    *string `json:"calendar_summary"`
	GoogleClientID     *string `json:"google_client_id"`
	GoogleClientSecret *string `json:"google_client_secret"`
}

type GoogleCalendarItemDTO struct {
	ID         string `json:"id"`
	Summary    string `json:"summary"`
	Primary    bool   `json:"primary"`
	AccessRole string `json:"access_role"`
}

type AppointmentCalendarSyncDTO struct {
	AppointmentID    uuid.UUID          `json:"appointment_id"`
	CustomerName     string             `json:"customer_name"`
	ServiceName      string             `json:"service_name"`
	ProfessionalName string             `json:"professional_name"`
	StartAt          time.Time          `json:"start_at"`
	SyncStatus       CalendarSyncStatus `json:"sync_status"`
	LastAction       CalendarSyncAction `json:"last_action"`
	AttemptCount     int                `json:"attempt_count"`
	LastError        string             `json:"last_error"`
	UpdatedAt        time.Time          `json:"updated_at"`
}

type CalendarEventInput struct {
	EventID      string            `json:"event_id,omitempty"`
	Summary      string            `json:"summary"`
	Description  string            `json:"description,omitempty"`
	StartAt      time.Time         `json:"start_at"`
	EndAt        time.Time         `json:"end_at"`
	TimeZone     string            `json:"time_zone,omitempty"`
	PrivateProps map[string]string `json:"private_props,omitempty"`
}

type OAuthTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
	Scope        string `json:"scope"`
}

type GoogleCalendarRepository interface {
	GetGoogleCalendarConfigByTenantID(ctx context.Context, tenantID uuid.UUID) (*TenantGoogleCalendarConfig, error)
	UpsertGoogleCalendarConfig(ctx context.Context, cfg *TenantGoogleCalendarConfig) error
	UpdateGoogleCalendarSyncMeta(ctx context.Context, tenantID uuid.UUID, lastSyncAt *time.Time, lastError string) error
	GetAppointmentCalendarSync(ctx context.Context, tenantID, appointmentID uuid.UUID, provider CalendarSyncProvider) (*AppointmentCalendarSync, error)
	UpsertAppointmentCalendarSync(ctx context.Context, syncRec *AppointmentCalendarSync) error
	ListFailedCalendarSyncs(ctx context.Context, tenantID uuid.UUID, provider CalendarSyncProvider) ([]AppointmentCalendarSync, error)
	CountFailedCalendarSyncs(ctx context.Context, tenantID uuid.UUID, provider CalendarSyncProvider) (int64, error)
}

type CalendarProvider interface {
	BuildAuthURL(clientID, redirectURI, state string) string
	ExchangeCode(ctx context.Context, clientID, clientSecret, redirectURI, code string) (*OAuthTokenResponse, error)
	RefreshToken(ctx context.Context, clientID, clientSecret, refreshToken string) (*OAuthTokenResponse, error)
	RevokeToken(ctx context.Context, token string) error
	GetUserEmail(ctx context.Context, accessToken string) (string, error)
	ListCalendars(ctx context.Context, accessToken string) ([]GoogleCalendarItemDTO, error)
	CreateEvent(ctx context.Context, accessToken, calendarID string, event CalendarEventInput) (string, error)
	UpdateEvent(ctx context.Context, accessToken, calendarID, eventID string, event CalendarEventInput) (string, error)
	DeleteEvent(ctx context.Context, accessToken, calendarID, eventID string) error
}

