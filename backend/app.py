#!/usr/bin/env python3
"""Growth OS MVP — stdlib-only backend (no secrets, no live integrations).

Tenant isolation: every business-owned row carries tenant_id and every
query is scoped by the authenticated user's tenant. Smart replies and
publishing require explicit human approval. Meta/WhatsApp are documented
integration stages only; nothing here calls them.
"""
import hashlib, hmac, json, os, re, secrets, sqlite3, time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import urlparse, parse_qs

ROOT = Path(__file__).resolve().parent.parent
DB_PATH = Path(os.environ.get("GROWTH_OS_DB", ROOT / "data" / "growth_os.db"))
PLANS = {"starter": {"price_egp": 499, "ai_credits": 200, "seats": 2},
         "growth": {"price_egp": 1499, "ai_credits": 1000, "seats": 5},
         "pro": {"price_egp": 3999, "ai_credits": 5000, "seats": 15}}

def db():
    DB_PATH.parent.mkdir(parents=True, exist_ok=True)
    c = sqlite3.connect(DB_PATH); c.row_factory = sqlite3.Row
    c.execute("PRAGMA foreign_keys=ON"); return c

def init_db():
    with db() as c:
        c.executescript("""
        CREATE TABLE IF NOT EXISTS tenants(id INTEGER PRIMARY KEY, name TEXT, plan TEXT DEFAULT 'starter', created_at INTEGER);
        CREATE TABLE IF NOT EXISTS users(id INTEGER PRIMARY KEY, tenant_id INTEGER REFERENCES tenants(id), email TEXT UNIQUE, password_hash TEXT, role TEXT DEFAULT 'owner');
        CREATE TABLE IF NOT EXISTS sessions(token TEXT PRIMARY KEY, user_id INTEGER REFERENCES users(id), expires_at INTEGER);
        CREATE TABLE IF NOT EXISTS business_profiles(tenant_id INTEGER PRIMARY KEY REFERENCES tenants(id), name TEXT, sector TEXT, city TEXT, offer TEXT, audience TEXT, tone TEXT);
        CREATE TABLE IF NOT EXISTS conversations(id INTEGER PRIMARY KEY, tenant_id INTEGER, channel TEXT, customer TEXT, message TEXT, status TEXT DEFAULT 'new', created_at INTEGER);
        CREATE TABLE IF NOT EXISTS reply_drafts(id INTEGER PRIMARY KEY, tenant_id INTEGER, conversation_id INTEGER, body TEXT, status TEXT DEFAULT 'pending_approval', created_at INTEGER);
        CREATE TABLE IF NOT EXISTS content_items(id INTEGER PRIMARY KEY, tenant_id INTEGER, title TEXT, body TEXT, channel TEXT, scheduled_at TEXT, status TEXT DEFAULT 'draft');
        CREATE TABLE IF NOT EXISTS ad_metrics(id INTEGER PRIMARY KEY, tenant_id INTEGER, campaign TEXT, spend_egp REAL, impressions INTEGER, clicks INTEGER, leads INTEGER, revenue_egp REAL);
        CREATE TABLE IF NOT EXISTS audit_log(id INTEGER PRIMARY KEY, tenant_id INTEGER, actor TEXT, action TEXT, detail TEXT, created_at INTEGER);
        CREATE TABLE IF NOT EXISTS magic_kits(id INTEGER PRIMARY KEY, tenant_id INTEGER, prompt TEXT, payload_json TEXT, status TEXT DEFAULT 'pending_approval', readiness INTEGER, created_at INTEGER);
        """)

def hash_pw(pw, salt=None):
    salt = salt or secrets.token_hex(8)
    return salt + "$" + hashlib.pbkdf2_hmac("sha256", pw.encode(), salt.encode(), 120_000).hex()

def check_pw(pw, stored):
    return hmac.compare_digest(hash_pw(pw, stored.split("$")[0]), stored)

def audit(c, tenant_id, actor, action, detail=""):
    c.execute("INSERT INTO audit_log(tenant_id,actor,action,detail,created_at) VALUES(?,?,?,?,?)",
              (tenant_id, actor, action, detail, int(time.time())))

def smart_reply(message, profile):
    name = (profile["name"] if profile else "نشاطنا")
    m = message.lower()
    if any(w in m for w in ["سعر", "بكام", "price"]):
        return f"أهلًا بيك في {name}، شكرًا لاهتمامك. ابعتلنا تفاصيل طلبك وهنرد عليك بالسعر والعرض المناسب فورًا."
    if any(w in m for w in ["حجز", "موعد", "book"]):
        return f"أهلًا بيك في {name}. يسعدنا نحجز لك، ابعتلنا اليوم والساعة المناسبين وهنأكد الحجز."
    return f"أهلًا بيك في {name}، وصلتنا رسالتك وهنرد عليك بالتفاصيل في أقرب وقت."

SECTORS = [
    ("عيادات", ["عيادة","أسنان","اسنان","تجميل","ليزر","دكتور","طبيب"], "حجز موعد واستشارة", "مرضى بيدوروا على خدمة موثوقة قريبة منهم"),
    ("مطاعم وكافيهات", ["مطعم","كافيه","أكل","اكل","برجر","بيتزا","قهوة"], "طلب وحجز ترابيزة", "ناس جعانة وعايزة تطلب بسرعة من غير لف"),
    ("متاجر وملابس", ["محل","ملابس","متجر","هدوم","أحذية","احذية","إكسسوار"], "شراء وتوصيل", "عملاء بيدوروا على منتج بسعر واضح وتوصيل سريع"),
    ("سيارات", ["سيارات","عربيات","معرض","صيانة سيارات"], "حجز معاينة أو صيانة", "عملاء بيقارنوا وبيحتاجوا رد سريع وواضح"),
    ("صالونات وسبا", ["صالون","حلاق","كوافير","سبا","باربر"], "حجز موعد", "عملاء عايزين يحجزوا بسرعة ويعرفوا السعر"),
    ("تعليم ودراسة", ["دراسة","تعليم","كورس","سنتر","مدرسة","جامعة"], "استشارة وحجز", "طلاب وأولياء أمور بيدوروا على ثقة ووضوح"),
]
CITIES = ["القاهرة","الجيزة","الإسكندرية","اسكندرية","مدينة نصر","التجمع","الشيخ زايد","المنصورة","طنطا","أسيوط","الرياض","جدة"]

def detect(prompt):
    sector, offer, audience = "خدمات محلية", "استشارة وحجز", "عملاء محليين بيدوروا على خدمة موثوقة"
    for name, keys, off, aud in SECTORS:
        if any(k in prompt for k in keys): sector, offer, audience = name, off, aud; break
    city = next((c for c in CITIES if c in prompt), "مدينتك")
    m = re.search(r"(?:اسمي|اسمها|اسمه|اسم النشاط)\s+([\w\u0600-\u06FF ]{2,30}?)(?:\s+في|،|,|$)", prompt)
    fallback = {"عيادات":"عيادتك","مطاعم وكافيهات":"مطعمك","متاجر وملابس":"محلك","سيارات":"معرضك","صالونات وسبا":"صالونك","تعليم ودراسة":"مركزك"}.get(sector, "نشاطك")
    name = fallback
    if m:
        words = [w for w in m.group(1).split() if w not in ("عيادة","أسنان","اسنان","مطعم","محل","معرض","صالون","في")]
        if words: name = " ".join(words[:3])
    return name, sector, city, offer, audience

def magic_kit(prompt):
    prompt = (prompt or "").strip()
    if len(prompt) < 8: raise ValueError("اكتب جملة واحدة عن نشاطك، مثال: عيادة أسنان في مدينة نصر بنعمل زراعة وفينير")
    name, sector, city, offer, audience = detect(prompt)
    readiness = 72 + min(20, len(prompt)//12)
    days = ["السبت","الأحد","الاثنين","الثلاثاء","الأربعاء","الخميس","الجمعة"]
    angles = ["مشكلة العميل وحلها","قبل وبعد / نتيجة","سؤال شائع وإجابته","عرض الأسبوع","ثقة وتقييمات","كواليس الشغل","دعوة حجز مباشرة"]
    calendar = [{"day": d, "angle": a, "channel": "facebook+instagram",
                 "caption": f"{a} عند {name} في {city}. ابعتلنا واتساب واحجز مكانك، الرد سريع والأسعار واضحة."}
                for d, a in zip(days, angles)]
    templates = [
        {"intent":"السعر","text":f"أهلًا بيك في {name} 👋 ابعتلنا طلبك بالظبط وهنبعتلك السعر والعرض المناسب على طول، من غير ما تستنى."},
        {"intent":"الحجز","text":f"أهلًا بيك في {name}. تحب تحجز إمتى؟ ابعتلنا اليوم والساعة المناسبين وهنأكد حجزك فورًا."},
        {"intent":"المكان","text":f"إحنا في {city}. ابعتلنا وهنبعتلك اللوكيشن وأقرب علامة مميزة."},
        {"intent":"متابعة عميل ساكت","text":f"أهلًا بيك، لسه مهتم بـ{offer} عند {name}؟ لو تحب نجهزلك أنسب عرض ونحجزلك مكان."},
        {"intent":"طلب تقييم","text":f"شكرًا لثقتك في {name} ❤️ رأيك بيفرق معانا، لو تجربتك كانت كويسة سيبلنا تقييم يساعد غيرك يوصّلنا."},
    ]
    return {
      "prompt": prompt, "generated_in": "seconds", "readiness_score": readiness,
      "profile": {"name": name, "sector": sector, "city": city, "offer": offer, "audience": audience, "tone": "عامية مصرية ودودة وواضحة"},
      "landing": {"headline": f"{name} — {offer} في {city} من غير انتظار",
                  "subheadline": f"رد سريع على واتساب، أسعار واضحة، وحجز في دقيقة. {audience}.",
                  "cta": "احجز على واتساب", "sections": ["العرض الأساسي","ليه إحنا","آراء العملاء","الأسئلة الشائعة","احجز دلوقتي"],
                  "offer_box": f"عرض أول مرة: {offer} + متابعة مجانية بعد الخدمة"},
      "whatsapp_templates": templates,
      "content_calendar_7d": calendar,
      "ad_plan": {"objective": "رسائل واتساب وحجوزات", "audience": f"{audience} — {city} ونطاق قريب",
                  "budget_test_egp_per_day": 150, "test_days": 3,
                  "angles": ["السعر الواضح","السرعة والحجز الفوري","الثقة والتقييمات"],
                  "measure": "تكلفة المحادثة والحجز المؤكد، مش اللايكات",
                  "rule": "لا صرف إعلاني بدون موافقة صاحب النشاط"},
      "next_actions": ["اعتمد الردود","انشر صفحة الهبوط","اربط واتساب الرسمي","ابدأ اختبار إعلان ٣ أيام بموافقتك"],
      "approval": "كل حاجة مسودة لحد اعتمادك البشري الصريح",
    }


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def send_json(self, code, obj):
        body = json.dumps(obj, ensure_ascii=False).encode()
        self.send_response(code); self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(body))); self.end_headers(); self.wfile.write(body)
    def body(self):
        n = int(self.headers.get("Content-Length", 0))
        return json.loads(self.rfile.read(n) or b"{}") if n else {}
    def user(self):
        tok = self.headers.get("Authorization", "").removeprefix("Bearer ").strip()
        if not tok: return None
        with db() as c:
            r = c.execute("SELECT u.* FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token=? AND s.expires_at>?", (tok, int(time.time()))).fetchone()
        return dict(r) if r else None
    def require(self, roles=None):
        u = self.user()
        if not u: self.send_json(401, {"error": "unauthorized"}); return None
        if roles and u["role"] not in roles:
            self.send_json(403, {"error": "forbidden", "role": u["role"]}); return None
        return u

    def do_GET(self):
        p = urlparse(self.path).path
        if p in ("/", "/index.html"):
            f = ROOT / "frontend" / "index.html"
            body = f.read_bytes()
            self.send_response(200); self.send_header("Content-Type", "text/html; charset=utf-8")
            self.send_header("Content-Length", str(len(body))); self.end_headers(); self.wfile.write(body); return
        if p == "/api/health": return self.send_json(200, {"ok": True, "service": "growth-os", "integrations": "documented-stages-only"})
        if p == "/api/plans": return self.send_json(200, PLANS)
        u = self.require()
        if not u: return
        t = u["tenant_id"]
        with db() as c:
            if p == "/api/me":
                prof = c.execute("SELECT * FROM business_profiles WHERE tenant_id=?", (t,)).fetchone()
                ten = c.execute("SELECT * FROM tenants WHERE id=?", (t,)).fetchone()
                return self.send_json(200, {"user": {k: u[k] for k in ("id", "email", "role")}, "tenant": dict(ten), "profile": dict(prof) if prof else None})
            if p == "/api/magic/kit":
                r = c.execute("SELECT * FROM magic_kits WHERE tenant_id=? ORDER BY id DESC LIMIT 1", (t,)).fetchone()
                if not r: return self.send_json(404, {"error": "no magic kit yet"})
                return self.send_json(200, {"id": r["id"], "status": r["status"], "readiness": r["readiness"], "kit": json.loads(r["payload_json"])})
            if p == "/api/inbox":
                rows = c.execute("SELECT * FROM conversations WHERE tenant_id=? ORDER BY id DESC", (t,)).fetchall()
                return self.send_json(200, [dict(r) for r in rows])
            if p == "/api/replies":
                rows = c.execute("SELECT * FROM reply_drafts WHERE tenant_id=? ORDER BY id DESC", (t,)).fetchall()
                return self.send_json(200, [dict(r) for r in rows])
            if p == "/api/content":
                rows = c.execute("SELECT * FROM content_items WHERE tenant_id=? ORDER BY id DESC", (t,)).fetchall()
                return self.send_json(200, [dict(r) for r in rows])
            if p == "/api/ads/summary":
                rows = c.execute("SELECT * FROM ad_metrics WHERE tenant_id=?", (t,)).fetchall()
                spend = sum(r["spend_egp"] for r in rows); leads = sum(r["leads"] for r in rows)
                clicks = sum(r["clicks"] for r in rows); imp = sum(r["impressions"] for r in rows)
                rev = sum(r["revenue_egp"] for r in rows)
                return self.send_json(200, {"campaigns": [dict(r) for r in rows], "spend_egp": spend,
                    "leads": leads, "cpl_egp": round(spend / leads, 2) if leads else None,
                    "ctr_pct": round(100 * clicks / imp, 2) if imp else None,
                    "roas": round(rev / spend, 2) if spend else None,
                    "verdict": "الإعلانات بتجيب عائد" if spend and rev > spend else "راجع الاستهداف والعرض قبل زيادة الميزانية"})
        return self.send_json(404, {"error": "not_found"})

    def do_POST(self):
        p = urlparse(self.path).path; data = self.body()
        if p == "/api/auth/register":
            email, pw = data.get("email", "").strip().lower(), data.get("password", "")
            if "@" not in email or len(pw) < 8: return self.send_json(400, {"error": "email and 8+ char password required"})
            try:
                with db() as c:
                    cur = c.execute("INSERT INTO tenants(name,created_at) VALUES(?,?)", (data.get("business_name", "نشاطي"), int(time.time())))
                    tid = cur.lastrowid
                    cur = c.execute("INSERT INTO users(tenant_id,email,password_hash,role) VALUES(?,?,?,'owner')", (tid, email, hash_pw(pw)))
                    uid = cur.lastrowid
                    c.execute("INSERT INTO business_profiles(tenant_id,name) VALUES(?,?)", (tid, data.get("business_name", "نشاطي")))
                    audit(c, tid, email, "register")
            except sqlite3.IntegrityError:
                return self.send_json(409, {"error": "email already registered"})
            return self.send_json(201, {"user_id": uid, "tenant_id": tid})
        if p == "/api/auth/login":
            with db() as c:
                r = c.execute("SELECT * FROM users WHERE email=?", (data.get("email", "").strip().lower(),)).fetchone()
                if not r or not check_pw(data.get("password", ""), r["password_hash"]):
                    return self.send_json(401, {"error": "invalid credentials"})
                tok = secrets.token_urlsafe(32)
                c.execute("INSERT INTO sessions VALUES(?,?,?)", (tok, r["id"], int(time.time()) + 86400))
            return self.send_json(200, {"token": tok, "role": r["role"]})
        if p == "/api/magic/demo":
            try: return self.send_json(200, magic_kit(data.get("prompt", "")))
            except ValueError as e: return self.send_json(400, {"error": str(e)})
        u = self.require()
        if not u: return
        t = u["tenant_id"]
        with db() as c:
            if p == "/api/magic/onboard":
                try: kit = magic_kit(data.get("prompt", ""))
                except ValueError as e: return self.send_json(400, {"error": str(e)})
                pr = kit["profile"]
                c.execute("INSERT INTO business_profiles(tenant_id,name,sector,city,offer,audience,tone) VALUES(?,?,?,?,?,?,?) "
                          "ON CONFLICT(tenant_id) DO UPDATE SET name=excluded.name,sector=excluded.sector,city=excluded.city,offer=excluded.offer,audience=excluded.audience,tone=excluded.tone",
                          (t, pr["name"], pr["sector"], pr["city"], pr["offer"], pr["audience"], pr["tone"]))
                for item in kit["content_calendar_7d"]:
                    c.execute("INSERT INTO content_items(tenant_id,title,body,channel,scheduled_at,status) VALUES(?,?,?,?,?,'draft')",
                              (t, item["day"]+" — "+item["angle"], item["caption"], item["channel"], item["day"]))
                cur = c.execute("INSERT INTO magic_kits(tenant_id,prompt,payload_json,readiness,created_at) VALUES(?,?,?,?,?)",
                                (t, kit["prompt"], json.dumps(kit, ensure_ascii=False), kit["readiness_score"], int(time.time())))
                audit(c, t, u["email"], "magic_onboard", str(cur.lastrowid))
                return self.send_json(201, {"id": cur.lastrowid, "status": "pending_approval", "kit": kit})
            if p == "/api/magic/approve":
                cur = c.execute("UPDATE magic_kits SET status='approved' WHERE tenant_id=? AND status='pending_approval'", (t,))
                if not cur.rowcount: return self.send_json(404, {"error": "no pending magic kit"})
                audit(c, t, u["email"], "magic_approved")
                return self.send_json(200, {"ok": True, "status": "approved", "note": "النشر والإرسال الفعلي يحتاج ربط قنوات رسمي معتمد"})
            if p == "/api/profile":
                c.execute("INSERT INTO business_profiles(tenant_id,name,sector,city,offer,audience,tone) VALUES(?,?,?,?,?,?,?) "
                          "ON CONFLICT(tenant_id) DO UPDATE SET name=excluded.name,sector=excluded.sector,city=excluded.city,offer=excluded.offer,audience=excluded.audience,tone=excluded.tone",
                          (t, data.get("name"), data.get("sector"), data.get("city"), data.get("offer"), data.get("audience"), data.get("tone")))
                audit(c, t, u["email"], "profile_update"); return self.send_json(200, {"ok": True})
            if p == "/api/magic/kit":
                r = c.execute("SELECT * FROM magic_kits WHERE tenant_id=? ORDER BY id DESC LIMIT 1", (t,)).fetchone()
                if not r: return self.send_json(404, {"error": "no magic kit yet"})
                return self.send_json(200, {"id": r["id"], "status": r["status"], "readiness": r["readiness"], "kit": json.loads(r["payload_json"])})
            if p == "/api/inbox":
                cur = c.execute("INSERT INTO conversations(tenant_id,channel,customer,message,created_at) VALUES(?,?,?,?,?)",
                                (t, data.get("channel", "whatsapp"), data.get("customer", "عميل"), data.get("message", ""), int(time.time())))
                return self.send_json(201, {"id": cur.lastrowid, "status": "new"})
            if p.startswith("/api/inbox/") and p.endswith("/draft-reply"):
                cid = int(p.split("/")[3])
                conv = c.execute("SELECT * FROM conversations WHERE id=? AND tenant_id=?", (cid, t)).fetchone()
                if not conv: return self.send_json(404, {"error": "conversation not found in your tenant"})
                prof = c.execute("SELECT * FROM business_profiles WHERE tenant_id=?", (t,)).fetchone()
                body = smart_reply(conv["message"], prof)
                cur = c.execute("INSERT INTO reply_drafts(tenant_id,conversation_id,body,created_at) VALUES(?,?,?,?)", (t, cid, body, int(time.time())))
                audit(c, t, u["email"], "reply_drafted", str(cid))
                return self.send_json(201, {"id": cur.lastrowid, "body": body, "status": "pending_approval"})
            if p.startswith("/api/replies/") and p.endswith("/approve"):
                rid = int(p.split("/")[3])
                cur = c.execute("UPDATE reply_drafts SET status='approved' WHERE id=? AND tenant_id=? AND status='pending_approval'", (rid, t))
                if not cur.rowcount: return self.send_json(404, {"error": "draft not found or already decided"})
                audit(c, t, u["email"], "reply_approved", str(rid))
                return self.send_json(200, {"ok": True, "status": "approved", "note": "الإرسال الفعلي يحتاج ربط قناة رسمي معتمد"})
            if p == "/api/content":
                cur = c.execute("INSERT INTO content_items(tenant_id,title,body,channel,scheduled_at,status) VALUES(?,?,?,?,?,'scheduled')",
                                (t, data.get("title"), data.get("body"), data.get("channel", "facebook"), data.get("scheduled_at")))
                return self.send_json(201, {"id": cur.lastrowid, "status": "scheduled"})
            if p.startswith("/api/content/") and p.endswith("/publish"):
                cid = int(p.split("/")[3])
                cur = c.execute("UPDATE content_items SET status='approved_for_publish' WHERE id=? AND tenant_id=?", (cid, t))
                if not cur.rowcount: return self.send_json(404, {"error": "content not found in your tenant"})
                audit(c, t, u["email"], "content_approved", str(cid))
                return self.send_json(200, {"ok": True, "status": "approved_for_publish", "note": "النشر الفعلي يحتاج ربط Meta رسمي معتمد"})
            if p == "/api/ads":
                cur = c.execute("INSERT INTO ad_metrics(tenant_id,campaign,spend_egp,impressions,clicks,leads,revenue_egp) VALUES(?,?,?,?,?,?,?)",
                                (t, data.get("campaign"), float(data.get("spend_egp", 0)), int(data.get("impressions", 0)),
                                 int(data.get("clicks", 0)), int(data.get("leads", 0)), float(data.get("revenue_egp", 0))))
                return self.send_json(201, {"id": cur.lastrowid})
            if p == "/api/subscription":
                plan = data.get("plan")
                if plan not in PLANS: return self.send_json(400, {"error": "unknown plan"})
                if u["role"] != "owner": return self.send_json(403, {"error": "owner only"})
                c.execute("UPDATE tenants SET plan=? WHERE id=?", (plan, t))
                audit(c, t, u["email"], "plan_change", plan)
                return self.send_json(200, {"ok": True, "plan": plan, "note": "الدفع الفعلي يحتاج بوابة دفع معتمدة"})
        return self.send_json(404, {"error": "not_found"})

    def do_GET_static(self): pass

def main():
    init_db()
    port = int(os.environ.get("PORT", "8000"))
    # Serve frontend at / by wrapping: simple static fallback in Handler via monkey patch below
    ThreadingHTTPServer(("127.0.0.1", port), Handler).serve_forever()

if __name__ == "__main__":
    main()
