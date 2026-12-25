-- Growth OS production schema (PostgreSQL). Every business-owned row
-- carries tenant_id; the API scopes every query by the caller's tenant.
CREATE TABLE IF NOT EXISTS tenants (
  id BIGSERIAL PRIMARY KEY, name TEXT NOT NULL,
  plan TEXT NOT NULL DEFAULT 'starter', created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS users (
  id BIGSERIAL PRIMARY KEY, tenant_id BIGINT NOT NULL REFERENCES tenants(id),
  email TEXT NOT NULL UNIQUE, password_hash TEXT NOT NULL,
  role TEXT NOT NULL DEFAULT 'owner');
CREATE TABLE IF NOT EXISTS sessions (
  token TEXT PRIMARY KEY, user_id BIGINT NOT NULL REFERENCES users(id),
  expires_at TIMESTAMPTZ NOT NULL);
CREATE TABLE IF NOT EXISTS business_profiles (
  tenant_id BIGINT PRIMARY KEY REFERENCES tenants(id), name TEXT, sector TEXT,
  city TEXT, offer TEXT, audience TEXT, tone TEXT);
CREATE TABLE IF NOT EXISTS conversations (
  id BIGSERIAL PRIMARY KEY, tenant_id BIGINT NOT NULL REFERENCES tenants(id),
  channel TEXT NOT NULL, customer TEXT, message TEXT,
  status TEXT NOT NULL DEFAULT 'new', created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS reply_drafts (
  id BIGSERIAL PRIMARY KEY, tenant_id BIGINT NOT NULL REFERENCES tenants(id),
  conversation_id BIGINT NOT NULL REFERENCES conversations(id), body TEXT,
  status TEXT NOT NULL DEFAULT 'pending_approval',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS content_items (
  id BIGSERIAL PRIMARY KEY, tenant_id BIGINT NOT NULL REFERENCES tenants(id),
  title TEXT, body TEXT, channel TEXT, scheduled_at TEXT,
  status TEXT NOT NULL DEFAULT 'draft');
CREATE TABLE IF NOT EXISTS ad_metrics (
  id BIGSERIAL PRIMARY KEY, tenant_id BIGINT NOT NULL REFERENCES tenants(id),
  campaign TEXT, spend_egp NUMERIC NOT NULL DEFAULT 0,
  impressions BIGINT NOT NULL DEFAULT 0, clicks BIGINT NOT NULL DEFAULT 0,
  leads BIGINT NOT NULL DEFAULT 0, revenue_egp NUMERIC NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS audit_log (
  id BIGSERIAL PRIMARY KEY, tenant_id BIGINT NOT NULL REFERENCES tenants(id),
  actor TEXT, action TEXT, detail TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS magic_kits (
  id BIGSERIAL PRIMARY KEY, tenant_id BIGINT NOT NULL REFERENCES tenants(id),
  prompt TEXT, payload JSONB NOT NULL,
  status TEXT NOT NULL DEFAULT 'pending_approval', readiness INT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE INDEX IF NOT EXISTS idx_conv_tenant ON conversations(tenant_id, id DESC);
CREATE INDEX IF NOT EXISTS idx_content_tenant ON content_items(tenant_id, id DESC);
CREATE INDEX IF NOT EXISTS idx_ads_tenant ON ad_metrics(tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_tenant ON audit_log(tenant_id, id DESC);

-- Brand decisions: saved decision reports, human approval, tenant isolation.
CREATE TABLE IF NOT EXISTS brand_decisions (
  id BIGSERIAL PRIMARY KEY,
  tenant_id BIGINT NOT NULL REFERENCES tenants(id),
  brand TEXT NOT NULL,
  report JSONB NOT NULL,
  status TEXT NOT NULL DEFAULT 'pending_approval',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_brand_decisions_tenant ON brand_decisions(tenant_id, id DESC);

-- Virtual office: per-tenant agent commands and approval tasks.
CREATE TABLE IF NOT EXISTS office_commands (
  id BIGSERIAL PRIMARY KEY,
  tenant_id BIGINT NOT NULL REFERENCES tenants(id),
  text TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS office_tasks (
  id BIGSERIAL PRIMARY KEY,
  tenant_id BIGINT NOT NULL REFERENCES tenants(id),
  command_id BIGINT NOT NULL REFERENCES office_commands(id),
  agent_id TEXT NOT NULL,
  title TEXT NOT NULL,
  result TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'pending_approval',
  due_days INT NOT NULL DEFAULT 1,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_office_tasks_tenant ON office_tasks(tenant_id, status);
