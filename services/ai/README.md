# Growth OS AI service (Python)

Python is used **only** here, for AI enrichment: smart-reply drafting,
content generation and analysis, called by the Go API. The website is
Next.js/TypeScript (`apps/web`) and the market API is Go (`services/api`).

Run: `python3 app.py` → `GET /health`, `POST /smart-reply`.
No model keys yet; responses are deterministic fallbacks and always
`pending_approval` — a human approves before anything is sent.
