import json, os, sys, tempfile, threading, urllib.request, urllib.error
sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "backend"))
os.environ["GROWTH_OS_DB"] = tempfile.mktemp(suffix=".db")
import app
from http.server import ThreadingHTTPServer

srv = ThreadingHTTPServer(("127.0.0.1", 0), app.Handler)
port = srv.server_address[1]
threading.Thread(target=srv.serve_forever, daemon=True).start()
app.init_db()
B = f"http://127.0.0.1:{port}"

def call(method, path, body=None, token=None):
    req = urllib.request.Request(B + path, method=method,
        data=json.dumps(body).encode() if body is not None else None,
        headers={"Content-Type": "application/json", **({"Authorization": "Bearer " + token} if token else {})})
    try:
        with urllib.request.urlopen(req) as r: return r.status, json.loads(r.read())
    except urllib.error.HTTPError as e: return e.code, json.loads(e.read())

def make(email, biz):
    s, _ = call("POST", "/api/auth/register", {"email": email, "password": "password123", "business_name": biz})
    assert s == 201, s
    s, j = call("POST", "/api/auth/login", {"email": email, "password": "password123"})
    assert s == 200 and j["token"]; return j["token"]

t1 = make("a@example.com", "عيادة النور")
t2 = make("b@example.com", "مطعم البيت")
s, j = call("POST", "/api/profile", {"name": "عيادة النور", "sector": "أسنان", "city": "القاهرة"}, t1); assert s == 200
s, j = call("POST", "/api/inbox", {"channel": "whatsapp", "customer": "أحمد", "message": "بكام زراعة الأسنان؟"}, t1)
assert s == 201; cid = j["id"]
# tenant isolation: tenant 2 cannot draft a reply to tenant 1's conversation
s, _ = call("POST", f"/api/inbox/{cid}/draft-reply", {}, t2); assert s == 404, s
s, j = call("POST", f"/api/inbox/{cid}/draft-reply", {}, t1)
assert s == 201 and j["status"] == "pending_approval" and "عيادة النور" in j["body"]; rid = j["id"]
s, j = call("POST", f"/api/replies/{rid}/approve", {}, t1); assert s == 200 and j["status"] == "approved"
s, j = call("POST", "/api/content", {"title": "عرض", "body": "خصم", "scheduled_at": "2026-12-26T10:00"}, t1); assert s == 201
s, j = call("POST", "/api/ads", {"campaign": "زراعة", "spend_egp": 1000, "impressions": 10000, "clicks": 300, "leads": 20, "revenue_egp": 5000}, t1); assert s == 201
s, j = call("GET", "/api/ads/summary", token=t1)
assert s == 200 and j["cpl_egp"] == 50 and j["roas"] == 5.0, j
s, j = call("POST", "/api/subscription", {"plan": "growth"}, t1); assert s == 200
s, _ = call("GET", "/api/inbox"); assert s == 401

# Magic onboarding: public demo, no registration
s, j = call("POST", "/api/magic/demo", {"prompt": "عيادة أسنان في مدينة نصر بنعمل زراعة وفينير وعايزين حجوزات أكتر"})
assert s == 200 and j["profile"]["sector"] == "عيادات" and j["profile"]["city"] == "مدينة نصر", j
assert len(j["content_calendar_7d"]) == 7 and len(j["whatsapp_templates"]) >= 5
assert j["landing"]["cta"] and j["ad_plan"]["budget_test_egp_per_day"] > 0 and 0 < j["readiness_score"] <= 100
s, _ = call("POST", "/api/magic/demo", {"prompt": "قصير"}); assert s == 400
# Authenticated onboard saves profile + 7 content drafts, pending approval
s, j = call("POST", "/api/magic/onboard", {"prompt": "مطعم برجر في الإسكندرية بنوصل بسرعة وعايزين طلبات أكتر"}, t1)
assert s == 201 and j["status"] == "pending_approval" and j["kit"]["profile"]["sector"] == "مطاعم وكافيهات", j
s, j = call("GET", "/api/content", token=t1); assert s == 200 and len(j) >= 7
s, j = call("GET", "/api/magic/kit", token=t1); assert s == 200 and j["status"] == "pending_approval"
# tenant isolation: tenant 2 has no kit
s, _ = call("GET", "/api/magic/kit", token=t2); assert s == 404
s, j = call("POST", "/api/magic/approve", {}, t1); assert s == 200 and j["status"] == "approved"
s, j = call("GET", "/api/magic/kit", token=t1); assert j["status"] == "approved"
print("MAGIC TESTS PASSED")
print("ALL TESTS PASSED")
srv.shutdown()
