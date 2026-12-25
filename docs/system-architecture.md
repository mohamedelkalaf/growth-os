# System Architecture — Growth OS (market production structure)

## Positioning
مساعد نمو وتسويق ذكي للمشاريع الصغيرة في مصر أولًا. الحلم الكبير (Growth OS بـ١٢ محركًا) هو الاتجاه، وMVP الضيق هو أول نسخة سوق. ده المنتج اللي هيشتغل للسوق.

## Stack — كل لغة في مكانها الأقوى
| الطبقة | التقنية | ليه |
|---|---|---|
| الموقع والواجهة | **Next.js + TypeScript** (`apps/web`) | أسرع تجربة مستخدم، عربي RTL، SEO للهبوط |
| API والرسائل والأتمتة | **Go** (`services/api`) | سرعة وتزامن عالي لصندوق الوارد والردود |
| الذكاء الاصطناعي فقط | **Python** (`services/ai`) | نماذج وتحليل، خدمة منفصلة ورا الـAPI |
| البيانات | **PostgreSQL** (`infra/migrations`) | عزل عملاء وموثوقية إنتاج |
| الكاش/الطوابير | **Redis** | جلسات ومهام مجدولة |
| التشغيل | **Docker Compose** (`docker-compose.yml`) | نشر واحد لكل الخدمات |

الموقع نفسه مش بايثون. بايثون خدمة AI منفصلة فقط.

## Modules (built)
- Auth (register/login, salted iterated hashing, bearer sessions) + owner role.
- Tenant isolation: every row carries `tenant_id`; every query is tenant-scoped; cross-tenant access returns 404 (tested).
- Business profile, unified inbox (whatsapp/facebook/instagram), smart-reply drafts with mandatory human approval.
- Content creation + scheduling + publish approval; ads analytics (CPL/CTR/ROAS + plain verdict).
- Subscriptions (starter 499 / growth 1499 / pro 3999 EGP test pricing), audit log, magic onboarding kit.
- Web pages: landing, login, dashboard, onboarding, inbox, content, ads, subscription.

## Local fallback
Without Docker/PostgreSQL the Go API runs with an in-memory store behind the
same HTTP contract, so the full flow is testable with zero secrets:
`go run ./services/api` + `npm --prefix apps/web run dev`.
Production switches persistence to PostgreSQL (schema in `infra/migrations`)
and Redis via `DATABASE_URL`/`REDIS_URL` — see `docs/deployment.md`.

## Integration stages (official APIs only, no scraping)
1. Meta app review + business verification → Facebook/Instagram inbox & publishing.
2. WhatsApp Business Platform (official Cloud API, opt-in, templates).
3. Ads platforms: read performance first; spend only with owner approval.
4. Egyptian payment gateway + invoicing/tax; AI model keys for `services/ai`.
Nothing is claimed live until its approval exists; endpoints say so explicitly.

## Guardrails
Human-in-the-loop for replies/publishing/ad spend; verified vs estimated
labeling; AI credits per plan; consent + deletion; per-tenant audit trail.
