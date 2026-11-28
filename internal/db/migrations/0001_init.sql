-- Schema inicial do Nervum Desktop (SQLite).
-- Porta do modelo de dados do nervum-django (Postgres) para um app local-first.
-- IDs em TEXT (UUID v4 gerados em Go), timestamps em TEXT (RFC3339).

CREATE TABLE IF NOT EXISTS billing_plans (
    id TEXT PRIMARY KEY,
    slug TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    stripe_price_id TEXT,
    features_json TEXT NOT NULL DEFAULT '{}',
    display_amount_cents INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS organizations (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    website TEXT,
    owner_id TEXT,
    stripe_customer_id TEXT,
    stripe_subscription_id TEXT,
    billing_plan_id TEXT REFERENCES billing_plans(id),
    subscription_status TEXT NOT NULL DEFAULT 'trialing',
    trial_ends_at TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    organization_id TEXT NOT NULL REFERENCES organizations(id),
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    full_name TEXT NOT NULL DEFAULT '',
    phone TEXT,
    address TEXT,
    timezone TEXT NOT NULL DEFAULT 'UTC',
    locale TEXT NOT NULL DEFAULT 'pt-BR',
    bio TEXT,
    github_username TEXT,
    role TEXT NOT NULL DEFAULT 'member',
    dashboard_defaults_json TEXT NOT NULL DEFAULT '{}',
    deleted_at TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id),
    expires_at TEXT NOT NULL,
    deleted_at TEXT,
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS environments (
    id TEXT PRIMARY KEY,
    organization_id TEXT NOT NULL REFERENCES organizations(id),
    name TEXT NOT NULL,
    description TEXT,
    status TEXT NOT NULL DEFAULT 'active',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS entities (
    id TEXT PRIMARY KEY,
    environment_id TEXT NOT NULL REFERENCES environments(id),
    type TEXT NOT NULL,
    name TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'unknown',
    owner_team TEXT,
    metadata_json TEXT NOT NULL DEFAULT '{}',
    health_check_url TEXT,
    health_check_method TEXT,
    health_check_headers_json TEXT NOT NULL DEFAULT '{}',
    health_check_expected_status INTEGER,
    last_health_check_at TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS relationships (
    id TEXT PRIMARY KEY,
    environment_id TEXT NOT NULL REFERENCES environments(id),
    from_entity_id TEXT NOT NULL REFERENCES entities(id),
    to_entity_id TEXT NOT NULL REFERENCES entities(id),
    type TEXT NOT NULL,
    metadata_json TEXT NOT NULL DEFAULT '{}',
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS teams (
    id TEXT PRIMARY KEY,
    organization_id TEXT NOT NULL REFERENCES organizations(id),
    name TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS team_environments (
    team_id TEXT NOT NULL REFERENCES teams(id),
    environment_id TEXT NOT NULL REFERENCES environments(id),
    PRIMARY KEY (team_id, environment_id)
);

CREATE TABLE IF NOT EXISTS team_roles (
    id TEXT PRIMARY KEY,
    team_id TEXT NOT NULL REFERENCES teams(id),
    name TEXT NOT NULL,
    environments_access TEXT NOT NULL DEFAULT 'view',
    map_access TEXT NOT NULL DEFAULT 'view',
    schemas_access TEXT NOT NULL DEFAULT 'view',
    flows_access TEXT NOT NULL DEFAULT 'view',
    docs_access TEXT NOT NULL DEFAULT 'view',
    repos_access TEXT NOT NULL DEFAULT 'view',
    can_manage_roster INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS user_teams (
    user_id TEXT NOT NULL REFERENCES users(id),
    team_id TEXT NOT NULL REFERENCES teams(id),
    role_id TEXT NOT NULL REFERENCES team_roles(id),
    PRIMARY KEY (user_id, team_id)
);

CREATE TABLE IF NOT EXISTS user_environment_access (
    user_id TEXT NOT NULL REFERENCES users(id),
    environment_id TEXT NOT NULL REFERENCES environments(id),
    level TEXT NOT NULL DEFAULT 'view',
    PRIMARY KEY (user_id, environment_id)
);

CREATE TABLE IF NOT EXISTS invitations (
    id TEXT PRIMARY KEY,
    organization_id TEXT NOT NULL REFERENCES organizations(id),
    email TEXT NOT NULL,
    token TEXT NOT NULL UNIQUE,
    role TEXT NOT NULL DEFAULT 'member',
    environment_id TEXT REFERENCES environments(id),
    status TEXT NOT NULL DEFAULT 'pending',
    expires_at TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS invitation_teams (
    invitation_id TEXT NOT NULL REFERENCES invitations(id),
    team_id TEXT NOT NULL REFERENCES teams(id),
    PRIMARY KEY (invitation_id, team_id)
);

CREATE TABLE IF NOT EXISTS integrations (
    id TEXT PRIMARY KEY,
    organization_id TEXT NOT NULL REFERENCES organizations(id),
    provider TEXT NOT NULL,
    access_token_enc BLOB,
    refresh_token_enc BLOB,
    expires_at TEXT,
    scopes TEXT,
    metadata_json TEXT NOT NULL DEFAULT '{}',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS payable_accounts (
    id TEXT PRIMARY KEY,
    organization_id TEXT NOT NULL REFERENCES organizations(id),
    name TEXT NOT NULL,
    recurrence TEXT NOT NULL DEFAULT 'monthly',
    due_day INTEGER,
    due_month INTEGER,
    due_date TEXT,
    amount_mode TEXT NOT NULL DEFAULT 'fixed',
    amount_cents INTEGER NOT NULL DEFAULT 0,
    currency TEXT NOT NULL DEFAULT 'BRL',
    category TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS payable_entries (
    id TEXT PRIMARY KEY,
    account_id TEXT NOT NULL REFERENCES payable_accounts(id),
    period TEXT NOT NULL,
    amount_cents INTEGER NOT NULL DEFAULT 0,
    due_date TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'open',
    paid_at TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    UNIQUE (account_id, period)
);

CREATE TABLE IF NOT EXISTS flows (
    id TEXT PRIMARY KEY,
    environment_id TEXT NOT NULL REFERENCES environments(id),
    name TEXT NOT NULL,
    description TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS flow_nodes (
    id TEXT PRIMARY KEY,
    flow_id TEXT NOT NULL REFERENCES flows(id),
    kind TEXT NOT NULL,
    label TEXT NOT NULL,
    pos_x REAL NOT NULL DEFAULT 0,
    pos_y REAL NOT NULL DEFAULT 0,
    entity_id TEXT REFERENCES entities(id),
    metadata_json TEXT NOT NULL DEFAULT '{}'
);

CREATE TABLE IF NOT EXISTS flow_edges (
    id TEXT PRIMARY KEY,
    flow_id TEXT NOT NULL REFERENCES flows(id),
    from_node_id TEXT NOT NULL REFERENCES flow_nodes(id),
    to_node_id TEXT NOT NULL REFERENCES flow_nodes(id),
    label TEXT,
    metadata_json TEXT NOT NULL DEFAULT '{}'
);

CREATE TABLE IF NOT EXISTS database_schemas (
    id TEXT PRIMARY KEY,
    environment_id TEXT NOT NULL REFERENCES environments(id),
    name TEXT NOT NULL,
    entity_id TEXT REFERENCES entities(id),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS schema_tables (
    id TEXT PRIMARY KEY,
    schema_id TEXT NOT NULL REFERENCES database_schemas(id),
    name TEXT NOT NULL,
    pos_x REAL NOT NULL DEFAULT 0,
    pos_y REAL NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS schema_columns (
    id TEXT PRIMARY KEY,
    table_id TEXT NOT NULL REFERENCES schema_tables(id),
    name TEXT NOT NULL,
    data_type TEXT NOT NULL,
    is_primary_key INTEGER NOT NULL DEFAULT 0,
    is_nullable INTEGER NOT NULL DEFAULT 1,
    default_value TEXT,
    ordinal INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS schema_foreign_keys (
    id TEXT PRIMARY KEY,
    table_id TEXT NOT NULL REFERENCES schema_tables(id),
    column_id TEXT NOT NULL REFERENCES schema_columns(id),
    ref_table_id TEXT NOT NULL REFERENCES schema_tables(id),
    ref_column_id TEXT NOT NULL REFERENCES schema_columns(id)
);

CREATE TABLE IF NOT EXISTS doc_pages (
    id TEXT PRIMARY KEY,
    environment_id TEXT NOT NULL REFERENCES environments(id),
    type TEXT NOT NULL DEFAULT 'page',
    title TEXT NOT NULL,
    content_md TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS doc_links (
    id TEXT PRIMARY KEY,
    doc_id TEXT NOT NULL REFERENCES doc_pages(id),
    entity_id TEXT REFERENCES entities(id),
    team_id TEXT REFERENCES teams(id),
    flow_id TEXT REFERENCES flows(id),
    schema_id TEXT REFERENCES database_schemas(id)
);

CREATE INDEX IF NOT EXISTS idx_users_org ON users(organization_id);
CREATE INDEX IF NOT EXISTS idx_environments_org ON environments(organization_id);
CREATE INDEX IF NOT EXISTS idx_entities_env ON entities(environment_id);
CREATE INDEX IF NOT EXISTS idx_relationships_env ON relationships(environment_id);
CREATE INDEX IF NOT EXISTS idx_payable_entries_account ON payable_entries(account_id);
