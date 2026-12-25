# Deployment — Growth OS

## Local (no secrets, no Docker)
```bash
# API (Go, in-memory fallback)
cd services/api && go run .            # http://localhost:8080/api/health
# Web (Next.js/TypeScript)
cd apps/web && npm install && npm run dev   # http://localhost:3000
# AI service (Python, optional)
python3 services/ai/app.py             # http://localhost:8090/health
```

## Tests
```bash
cd services/api && go test ./...       # auth, isolation, inbox, ads, magic
cd apps/web && npm run typecheck && npm run build
```

## Production (one host)
```bash
cp .env.example .env   # set POSTGRES_PASSWORD, domains, CORS_ORIGIN
docker compose up -d --build
```
Services: web :3000, api :8080, ai :8090, postgres :5432 (schema auto-applied
from `infra/migrations`), redis :6379. Put a reverse proxy with HTTPS in
front (Caddy/Nginx), point the domain + `api.` subdomain at the host, set
`NEXT_PUBLIC_API_URL=https://api.<domain>` and `CORS_ORIGIN=https://<domain>`,
back up the `pgdata` volume daily, and keep secrets only in server `.env`.

## Still needed before public launch
Domain + hosting, PostgreSQL password/secrets management, Meta app review +
business verification, WhatsApp Business Platform approval, Egyptian payment
gateway + invoicing, AI model keys, privacy/terms pages, support channel.
