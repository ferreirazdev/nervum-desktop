// Package models contém as structs de domínio compartilhadas por todos os
// módulos, portadas dos models Django originais (nervum-django/apps/*).
package models

// Organization é o tenant. No desktop app, cada instalação local normalmente
// tem uma única organização ativa, mas o modelo é mantido para permitir
// sincronização futura com múltiplos workspaces.
type Organization struct {
	ID                   string  `db:"id" json:"id"`
	Name                 string  `db:"name" json:"name"`
	Website              *string `db:"website" json:"website,omitempty"`
	OwnerID              *string `db:"owner_id" json:"ownerId,omitempty"`
	StripeCustomerID     *string `db:"stripe_customer_id" json:"stripeCustomerId,omitempty"`
	StripeSubscriptionID *string `db:"stripe_subscription_id" json:"stripeSubscriptionId,omitempty"`
	BillingPlanID        *string `db:"billing_plan_id" json:"billingPlanId,omitempty"`
	SubscriptionStatus   string  `db:"subscription_status" json:"subscriptionStatus"`
	TrialEndsAt          *string `db:"trial_ends_at" json:"trialEndsAt,omitempty"`
	CreatedAt            string  `db:"created_at" json:"createdAt"`
	UpdatedAt            string  `db:"updated_at" json:"updatedAt"`
}

type BillingPlan struct {
	ID                 string  `db:"id" json:"id"`
	Slug               string  `db:"slug" json:"slug"`
	Name               string  `db:"name" json:"name"`
	StripePriceID      *string `db:"stripe_price_id" json:"stripePriceId,omitempty"`
	FeaturesJSON       string  `db:"features_json" json:"featuresJson"`
	DisplayAmountCents int     `db:"display_amount_cents" json:"displayAmountCents"`
	CreatedAt          string  `db:"created_at" json:"createdAt"`
}

// User é um membro da organização. Senha é armazenada como hash bcrypt;
// autenticação é local (sem OAuth corporativo nesta fase).
type User struct {
	ID                    string  `db:"id" json:"id"`
	OrganizationID        string  `db:"organization_id" json:"organizationId"`
	Email                 string  `db:"email" json:"email"`
	PasswordHash          string  `db:"password_hash" json:"-"`
	FullName              string  `db:"full_name" json:"fullName"`
	Phone                 *string `db:"phone" json:"phone,omitempty"`
	Address               *string `db:"address" json:"address,omitempty"`
	Timezone              string  `db:"timezone" json:"timezone"`
	Locale                string  `db:"locale" json:"locale"`
	Bio                   *string `db:"bio" json:"bio,omitempty"`
	GithubUsername        *string `db:"github_username" json:"githubUsername,omitempty"`
	Role                  string  `db:"role" json:"role"`
	DashboardDefaultsJSON string  `db:"dashboard_defaults_json" json:"dashboardDefaultsJson"`
	DeletedAt             *string `db:"deleted_at" json:"-"`
	CreatedAt             string  `db:"created_at" json:"createdAt"`
	UpdatedAt             string  `db:"updated_at" json:"updatedAt"`
}

type Session struct {
	ID        string  `db:"id" json:"id"`
	UserID    string  `db:"user_id" json:"userId"`
	ExpiresAt string  `db:"expires_at" json:"expiresAt"`
	DeletedAt *string `db:"deleted_at" json:"-"`
	CreatedAt string  `db:"created_at" json:"createdAt"`
}

type Environment struct {
	ID             string  `db:"id" json:"id"`
	OrganizationID string  `db:"organization_id" json:"organizationId"`
	Name           string  `db:"name" json:"name"`
	Description    *string `db:"description" json:"description,omitempty"`
	Status         string  `db:"status" json:"status"`
	CreatedAt      string  `db:"created_at" json:"createdAt"`
	UpdatedAt      string  `db:"updated_at" json:"updatedAt"`
}

// Entity representa um nó do mapa de sistemas (serviço, banco, fila, etc).
type Entity struct {
	ID                        string  `db:"id" json:"id"`
	EnvironmentID             string  `db:"environment_id" json:"environmentId"`
	Type                      string  `db:"type" json:"type"`
	Name                      string  `db:"name" json:"name"`
	Status                    string  `db:"status" json:"status"`
	OwnerTeam                 *string `db:"owner_team" json:"ownerTeam,omitempty"`
	MetadataJSON              string  `db:"metadata_json" json:"metadataJson"`
	HealthCheckURL            *string `db:"health_check_url" json:"healthCheckUrl,omitempty"`
	HealthCheckMethod         *string `db:"health_check_method" json:"healthCheckMethod,omitempty"`
	HealthCheckHeadersJSON    string  `db:"health_check_headers_json" json:"healthCheckHeadersJson"`
	HealthCheckExpectedStatus *int    `db:"health_check_expected_status" json:"healthCheckExpectedStatus,omitempty"`
	LastHealthCheckAt         *string `db:"last_health_check_at" json:"lastHealthCheckAt,omitempty"`
	CreatedAt                 string  `db:"created_at" json:"createdAt"`
	UpdatedAt                 string  `db:"updated_at" json:"updatedAt"`
}

type Relationship struct {
	ID            string `db:"id" json:"id"`
	EnvironmentID string `db:"environment_id" json:"environmentId"`
	FromEntityID  string `db:"from_entity_id" json:"fromEntityId"`
	ToEntityID    string `db:"to_entity_id" json:"toEntityId"`
	Type          string `db:"type" json:"type"`
	MetadataJSON  string `db:"metadata_json" json:"metadataJson"`
	CreatedAt     string `db:"created_at" json:"createdAt"`
}

type Team struct {
	ID             string `db:"id" json:"id"`
	OrganizationID string `db:"organization_id" json:"organizationId"`
	Name           string `db:"name" json:"name"`
	CreatedAt      string `db:"created_at" json:"createdAt"`
	UpdatedAt      string `db:"updated_at" json:"updatedAt"`
}

type TeamRole struct {
	ID                 string `db:"id" json:"id"`
	TeamID             string `db:"team_id" json:"teamId"`
	Name               string `db:"name" json:"name"`
	EnvironmentsAccess string `db:"environments_access" json:"environmentsAccess"`
	MapAccess          string `db:"map_access" json:"mapAccess"`
	SchemasAccess      string `db:"schemas_access" json:"schemasAccess"`
	FlowsAccess        string `db:"flows_access" json:"flowsAccess"`
	DocsAccess         string `db:"docs_access" json:"docsAccess"`
	ReposAccess        string `db:"repos_access" json:"reposAccess"`
	CanManageRoster    bool   `db:"can_manage_roster" json:"canManageRoster"`
	CreatedAt          string `db:"created_at" json:"createdAt"`
}

type Invitation struct {
	ID             string  `db:"id" json:"id"`
	OrganizationID string  `db:"organization_id" json:"organizationId"`
	Email          string  `db:"email" json:"email"`
	Token          string  `db:"token" json:"token"`
	Role           string  `db:"role" json:"role"`
	EnvironmentID  *string `db:"environment_id" json:"environmentId,omitempty"`
	Status         string  `db:"status" json:"status"`
	ExpiresAt      string  `db:"expires_at" json:"expiresAt"`
	CreatedAt      string  `db:"created_at" json:"createdAt"`
}

// Integration guarda credenciais de provedores externos (GitHub, GCloud,
// Sentry, Jira). Tokens ficam criptografados (ver internal/integrations/crypto.go).
type Integration struct {
	ID              string  `db:"id" json:"id"`
	OrganizationID  string  `db:"organization_id" json:"organizationId"`
	Provider        string  `db:"provider" json:"provider"`
	AccessTokenEnc  []byte  `db:"access_token_enc" json:"-"`
	RefreshTokenEnc []byte  `db:"refresh_token_enc" json:"-"`
	ExpiresAt       *string `db:"expires_at" json:"expiresAt,omitempty"`
	Scopes          *string `db:"scopes" json:"scopes,omitempty"`
	MetadataJSON    string  `db:"metadata_json" json:"metadataJson"`
	CreatedAt       string  `db:"created_at" json:"createdAt"`
	UpdatedAt       string  `db:"updated_at" json:"updatedAt"`
}

type PayableAccount struct {
	ID             string  `db:"id" json:"id"`
	OrganizationID string  `db:"organization_id" json:"organizationId"`
	Name           string  `db:"name" json:"name"`
	Recurrence     string  `db:"recurrence" json:"recurrence"` // once | monthly | yearly
	DueDay         *int    `db:"due_day" json:"dueDay,omitempty"`
	DueMonth       *int    `db:"due_month" json:"dueMonth,omitempty"`
	DueDate        *string `db:"due_date" json:"dueDate,omitempty"`
	AmountMode     string  `db:"amount_mode" json:"amountMode"` // fixed | on_entry
	AmountCents    int     `db:"amount_cents" json:"amountCents"`
	Currency       string  `db:"currency" json:"currency"`
	Category       *string `db:"category" json:"category,omitempty"`
	CreatedAt      string  `db:"created_at" json:"createdAt"`
	UpdatedAt      string  `db:"updated_at" json:"updatedAt"`
}

type PayableEntry struct {
	ID          string  `db:"id" json:"id"`
	AccountID   string  `db:"account_id" json:"accountId"`
	Period      string  `db:"period" json:"period"` // YYYY-MM
	AmountCents int     `db:"amount_cents" json:"amountCents"`
	DueDate     string  `db:"due_date" json:"dueDate"`
	Status      string  `db:"status" json:"status"` // open | paid
	PaidAt      *string `db:"paid_at" json:"paidAt,omitempty"`
	CreatedAt   string  `db:"created_at" json:"createdAt"`
	UpdatedAt   string  `db:"updated_at" json:"updatedAt"`
}

type Flow struct {
	ID            string  `db:"id" json:"id"`
	EnvironmentID string  `db:"environment_id" json:"environmentId"`
	Name          string  `db:"name" json:"name"`
	Description   *string `db:"description" json:"description,omitempty"`
	CreatedAt     string  `db:"created_at" json:"createdAt"`
	UpdatedAt     string  `db:"updated_at" json:"updatedAt"`
}

type FlowNode struct {
	ID           string  `db:"id" json:"id"`
	FlowID       string  `db:"flow_id" json:"flowId"`
	Kind         string  `db:"kind" json:"kind"` // step | decision | external | queue | actor
	Label        string  `db:"label" json:"label"`
	PosX         float64 `db:"pos_x" json:"posX"`
	PosY         float64 `db:"pos_y" json:"posY"`
	EntityID     *string `db:"entity_id" json:"entityId,omitempty"`
	MetadataJSON string  `db:"metadata_json" json:"metadataJson"`
}

type FlowEdge struct {
	ID           string  `db:"id" json:"id"`
	FlowID       string  `db:"flow_id" json:"flowId"`
	FromNodeID   string  `db:"from_node_id" json:"fromNodeId"`
	ToNodeID     string  `db:"to_node_id" json:"toNodeId"`
	Label        *string `db:"label" json:"label,omitempty"`
	MetadataJSON string  `db:"metadata_json" json:"metadataJson"`
}

type DatabaseSchema struct {
	ID            string  `db:"id" json:"id"`
	EnvironmentID string  `db:"environment_id" json:"environmentId"`
	Name          string  `db:"name" json:"name"`
	EntityID      *string `db:"entity_id" json:"entityId,omitempty"`
	CreatedAt     string  `db:"created_at" json:"createdAt"`
	UpdatedAt     string  `db:"updated_at" json:"updatedAt"`
}

type SchemaTable struct {
	ID       string  `db:"id" json:"id"`
	SchemaID string  `db:"schema_id" json:"schemaId"`
	Name     string  `db:"name" json:"name"`
	PosX     float64 `db:"pos_x" json:"posX"`
	PosY     float64 `db:"pos_y" json:"posY"`
}

type SchemaColumn struct {
	ID           string  `db:"id" json:"id"`
	TableID      string  `db:"table_id" json:"tableId"`
	Name         string  `db:"name" json:"name"`
	DataType     string  `db:"data_type" json:"dataType"`
	IsPrimaryKey bool    `db:"is_primary_key" json:"isPrimaryKey"`
	IsNullable   bool    `db:"is_nullable" json:"isNullable"`
	DefaultValue *string `db:"default_value" json:"defaultValue,omitempty"`
	Ordinal      int     `db:"ordinal" json:"ordinal"`
}

type SchemaForeignKey struct {
	ID          string `db:"id" json:"id"`
	TableID     string `db:"table_id" json:"tableId"`
	ColumnID    string `db:"column_id" json:"columnId"`
	RefTableID  string `db:"ref_table_id" json:"refTableId"`
	RefColumnID string `db:"ref_column_id" json:"refColumnId"`
}

type DocPage struct {
	ID            string `db:"id" json:"id"`
	EnvironmentID string `db:"environment_id" json:"environmentId"`
	Type          string `db:"type" json:"type"` // page | adr | runbook | rfc | product_brief | glossary | api_note
	Title         string `db:"title" json:"title"`
	ContentMD     string `db:"content_md" json:"contentMd"`
	CreatedAt     string `db:"created_at" json:"createdAt"`
	UpdatedAt     string `db:"updated_at" json:"updatedAt"`
}

type DocLink struct {
	ID       string  `db:"id" json:"id"`
	DocID    string  `db:"doc_id" json:"docId"`
	EntityID *string `db:"entity_id" json:"entityId,omitempty"`
	TeamID   *string `db:"team_id" json:"teamId,omitempty"`
	FlowID   *string `db:"flow_id" json:"flowId,omitempty"`
	SchemaID *string `db:"schema_id" json:"schemaId,omitempty"`
}
