#!/usr/bin/env python3
"""Growth OS AI service — Python lives here only, for AI enrichment.

The market product's website is Next.js/TypeScript and its API is Go.
This service will host model calls (reply drafting, content, analysis)
behind the Go API once model keys exist. Today it exposes health and a
deterministic smart-reply fallback; no secrets, no external calls.
"""
import json, os
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer


def smart_reply(message: str, business: str = "نشاطنا") -> str:
    m = message.lower()
    if any(w in m for w in ("سعر", "بكام", "price")):
        return f"أهلًا بيك في {business}، ابعتلنا تفاصيل طلبك وهنرد بالسعر والعرض المناسب فورًا."
    if any(w in m for w in ("حجز", "موعد", "book")):
        return f"أهلًا بيك في {business}. ابعتلنا اليوم والساعة المناسبين وهنأكد الحجز."
    return f"أهلًا بيك في {business}، وصلتنا رسالتك وهنرد عليك في أقرب وقت."


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass

    def _json(self, code, obj):
        body = json.dumps(obj, ensure_ascii=False).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        if self.path == "/health":
            return self._json(200, {"ok": True, "service": "growth-os-ai", "runtime": "python"})
        return self._json(404, {"error": "not_found"})

    def do_POST(self):
        if self.path != "/smart-reply":
            return self._json(404, {"error": "not_found"})
        n = int(self.headers.get("Content-Length", 0))
        data = json.loads(self.rfile.read(n) or b"{}") if n else {}
        return self._json(200, {
            "body": smart_reply(data.get("message", ""), data.get("business", "نشاطنا")),
            "status": "pending_approval",
            "note": "مسودة تستنى اعتماد بشري قبل أي إرسال",
        })


if __name__ == "__main__":
    ThreadingHTTPServer(("0.0.0.0", int(os.environ.get("PORT", "8090"))), Handler).serve_forever()
