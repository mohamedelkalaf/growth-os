-- Growth OS v1: five connected modules on one Business Digital Twin.
-- Organization -> Workspace(tenant) -> Business -> Branches. Every row is
-- tenant-scoped; RLS enforces isolation for agencies with many clients.
CREATE TABLE IF NOT EXISTS organizations (
  id BIGSERIAL PRIMARY KEY, name TEXT NOT NULL, kind TEXT NOT NULL DEFAULT 'business',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now());
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS organization_id BIGINT REFERENCES organizations(id);

CREATE TABLE IF NOT EXISTS business_core (
  tenant_id BIGINT PRIMARY KEY REFERENCES tenants(id), name TEXT, sector TEXT, city TEXT,
  branches JSONB NOT NULL DEFAULT '[]', products JSONB NOT NULL DEFAULT '[]', goals JSONB NOT NULL DEFAULT '[]');
CREATE TABLE IF NOT EXISTS transactions (
  id BIGSERIAL PRIMARY KEY, tenant_id BIGINT NOT NULL REFERENCES tenants(id),
  date DATE, branch TEXT, product TEXT, channel TEXT, customer_id TEXT,
  revenue_egp NUMERIC NOT NULL DEFAULT 0, cogs_egp NUMERIC NOT NULL DEFAULT 0,
  orders NUMERIC NOT NULL DEFAULT 0, marketing_spend_egp NUMERIC NOT NULL DEFAULT 0,
  leads NUMERIC NOT NULL DEFAULT 0, qualified_leads NUMERIC NOT NULL DEFAULT 0,
  source TEXT NOT NULL DEFAULT 'csv-import', created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS customers (
  id BIGSERIAL PRIMARY KEY, tenant_id BIGINT NOT NULL REFERENCES tenants(id),
  external_id TEXT, name TEXT, branch TEXT, segment TEXT, last_purchase DATE,
  orders NUMERIC NOT NULL DEFAULT 0, revenue_egp NUMERIC NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS competitors (
  id BIGSERIAL PRIMARY KEY, tenant_id BIGINT NOT NULL REFERENCES tenants(id),
  name TEXT NOT NULL, price_egp NUMERIC, rating NUMERIC, reviews NUMERIC,
  offer TEXT, source TEXT NOT NULL, observed_on DATE);
CREATE TABLE IF NOT EXISTS market_signals (
  id BIGSERIAL PRIMARY KEY, tenant_id BIGINT NOT NULL REFERENCES tenants(id),
  title TEXT NOT NULL, finding TEXT, evidence TEXT NOT NULL, source TEXT NOT NULL,
  observed_on DATE, confidence NUMERIC, impact TEXT, recommended_action TEXT);
CREATE TABLE IF NOT EXISTS growth_plans (
  id BIGSERIAL PRIMARY KEY, tenant_id BIGINT NOT NULL REFERENCES tenants(id),
  opportunity_id TEXT, title TEXT NOT NULL, objective TEXT, owner TEXT,
  budget_egp NUMERIC NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'pending_approval',
  tasks JSONB NOT NULL DEFAULT '[]', baseline_revenue_egp NUMERIC,
  expected_impact_egp NUMERIC, actual_revenue_egp NUMERIC, actual_cost_egp NUMERIC,
  approved_by TEXT, created_at TIMESTAMPTZ NOT NULL DEFAULT now());

CREATE INDEX IF NOT EXISTS idx_tx_tenant_date ON transactions(tenant_id, date);
CREATE INDEX IF NOT EXISTS idx_customers_tenant ON customers(tenant_id);
CREATE INDEX IF NOT EXISTS idx_competitors_tenant ON competitors(tenant_id);
CREATE INDEX IF NOT EXISTS idx_signals_tenant ON market_signals(tenant_id);
CREATE INDEX IF NOT EXISTS idx_plans_tenant ON growth_plans(tenant_id, status);

-- Row Level Security: app sets app.tenant_id per request.
DO $$
DECLARE t TEXT;
BEGIN
  FOREACH t IN ARRAY ARRAY['business_core','transactions','customers','competitors','market_signals','growth_plans']
  LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('DROP POLICY IF EXISTS tenant_isolation ON %I', t);
    EXECUTE format('CREATE POLICY tenant_isolation ON %I USING (tenant_id = current_setting(''app.tenant_id'', true)::bigint)', t);
  END LOOP;
END $$;
