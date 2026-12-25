# Database Blueprint — Growth OS

MVP uses SQLite; production target PostgreSQL with row-level security per tenant.

| Table | Purpose | Key fields |
|---|---|---|
| tenants | one row per business | id, name, plan, created_at |
| users | login + role | id, tenant_id, email (unique), password_hash, role |
| sessions | bearer tokens | token, user_id, expires_at |
| business_profiles | Business DNA seed | tenant_id (PK), name, sector, city, offer, audience, tone |
| conversations | unified inbox | id, tenant_id, channel, customer, message, status, created_at |
| reply_drafts | smart replies awaiting approval | id, tenant_id, conversation_id, body, status |
| content_items | content + schedule | id, tenant_id, title, body, channel, scheduled_at, status |
| ad_metrics | simplified ads analytics | id, tenant_id, campaign, spend_egp, impressions, clicks, leads, revenue_egp |
| audit_log | who did what | id, tenant_id, actor, action, detail, created_at |

## Rules
- Every business-owned table has `tenant_id`; all queries filter by the authenticated tenant.
- Passwords: PBKDF2-HMAC-SHA256 with per-user salt. No secrets in repo.
- Future entities (12-engine roadmap): branches, products, customers (Customer 360/RFM), competitors, locations (PostGIS/H3), reviews, campaigns, creatives, leads, sales, tasks, ai_agents, automations, marketplace providers/projects/payments.
