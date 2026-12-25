# System Architecture — Growth OS

## Positioning
مساعد نمو وتسويق ذكي للمشاريع الصغيرة في مصر أولًا. ليس منصة شاملة لكل شيء من اليوم الأول؛ الحلم الكبير (Growth OS بـ١٢ محركًا) هو الاتجاه، وMVP الضيق هو أول نسخة سوق.

## MVP modules (built in this repo)
- Auth (register/login, hashed passwords, bearer sessions) + roles (owner; staff roles next).
- Tenant isolation: every row carries `tenant_id`; every query is tenant-scoped; cross-tenant access returns 404.
- Business profile (Business DNA seed).
- Unified inbox (WhatsApp/Facebook/Instagram channels as data; live connection is a later official-API stage).
- Smart reply drafts with mandatory human approval before any send.
- Content creation + scheduling + publish approval.
- Simplified ads analytics (spend, CPL, CTR, ROAS, plain-language verdict).
- Subscriptions (starter/growth/pro test pricing) + audit log.

## Stack (MVP)
Python 3 stdlib HTTP server + SQLite, Arabic RTL frontend in one HTML file. Zero dependencies, zero secrets, runs anywhere for validation. Production path: Next.js + FastAPI + PostgreSQL (+PostGIS/pgvector), Redis, modular monolith first — see launch plan.

## Integration stages (official APIs only, no scraping)
1. Meta: Facebook/Instagram pages, Messenger/IG inbox, content publishing — requires Meta app review + business verification.
2. WhatsApp Business Platform: official Cloud API, template messages, opt-in.
3. Meta Ads / Google Ads / TikTok Ads: read performance first; campaign creation later, always with owner approval before spend.
4. Payments: Egyptian gateway (cards/wallets) + invoicing/tax.
No integration is claimed live in this codebase; endpoints return explicit notes where a live connection is required.

## Guardrails
Human-in-the-loop for replies/publishing/ad spend; verified vs estimated data labeling; AI credits per plan; privacy consent + deletion; audit trail per tenant.
