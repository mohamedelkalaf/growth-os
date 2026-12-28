// Growth OS API — Go service for auth, tenant isolation, unified inbox,
// smart-reply approval, content scheduling, ads analytics, subscriptions
// and audit. Standard library only: no secrets, no live Meta/WhatsApp calls.
// Production persistence is PostgreSQL + Redis (see docker-compose.yml and
// infra/migrations); the in-memory store is the local/test fallback behind
// the same HTTP contract.
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Plan struct {
	PriceEGP  int `json:"price_egp"`
	AICredits int `json:"ai_credits"`
	Seats     int `json:"seats"`
}

var plans = map[string]Plan{
	"starter": {499, 200, 2},
	"growth":  {1499, 1000, 5},
	"pro":     {3999, 5000, 15},
}

type Tenant struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Plan      string `json:"plan"`
	CreatedAt int64  `json:"created_at"`
}
type User struct {
	ID           int64  `json:"id"`
	TenantID     int64  `json:"tenant_id"`
	Email        string `json:"email"`
	PasswordHash string `json:"password_hash"`
	Role         string `json:"role"`
}
type Profile struct {
	TenantID int64  `json:"tenant_id"`
	Name     string `json:"name"`
	Sector   string `json:"sector"`
	City     string `json:"city"`
	Offer    string `json:"offer"`
	Audience string `json:"audience"`
	Tone     string `json:"tone"`
}
type Conversation struct {
	ID        int64  `json:"id"`
	TenantID  int64  `json:"tenant_id"`
	Channel   string `json:"channel"`
	Customer  string `json:"customer"`
	Message   string `json:"message"`
	Status    string `json:"status"`
	CreatedAt int64  `json:"created_at"`
}
type ReplyDraft struct {
	ID             int64  `json:"id"`
	TenantID       int64  `json:"tenant_id"`
	ConversationID int64  `json:"conversation_id"`
	Body           string `json:"body"`
	Status         string `json:"status"`
	CreatedAt      int64  `json:"created_at"`
}
type ContentItem struct {
	ID          int64  `json:"id"`
	TenantID    int64  `json:"tenant_id"`
	Title       string `json:"title"`
	Body        string `json:"body"`
	Channel     string `json:"channel"`
	ScheduledAt string `json:"scheduled_at"`
	Status      string `json:"status"`
}
type AdMetric struct {
	ID          int64   `json:"id"`
	TenantID    int64   `json:"tenant_id"`
	Campaign    string  `json:"campaign"`
	SpendEGP    float64 `json:"spend_egp"`
	Impressions int64   `json:"impressions"`
	Clicks      int64   `json:"clicks"`
	Leads       int64   `json:"leads"`
	RevenueEGP  float64 `json:"revenue_egp"`
}
type AuditEntry struct {
	ID        int64  `json:"id"`
	TenantID  int64  `json:"tenant_id"`
	Actor     string `json:"actor"`
	Action    string `json:"action"`
	Detail    string `json:"detail"`
	CreatedAt int64  `json:"created_at"`
}
type MagicKit struct {
	ID        int64           `json:"id"`
	TenantID  int64           `json:"tenant_id"`
	Prompt    string          `json:"prompt"`
	Payload   json.RawMessage `json:"kit"`
	Status    string          `json:"status"`
	Readiness int             `json:"readiness"`
	CreatedAt int64           `json:"created_at"`
}
type session struct {
	userID  int64
	expires int64
}

type store struct {
	mu             sync.RWMutex
	seq            int64
	tenants        map[int64]*Tenant
	users          map[int64]*User
	usersByEmail   map[string]*User
	sessions       map[string]session
	profiles       map[int64]*Profile
	conversations  map[int64]*Conversation
	replies        map[int64]*ReplyDraft
	content        map[int64]*ContentItem
	ads            map[int64]*AdMetric
	audit          []AuditEntry
	kits           map[int64]*MagicKit
	decisions      map[int64]*SavedDecision
	officeTasks    map[int64]*OfficeTask
	officeCommands map[int64]*OfficeCommand
	business       map[int64]*BusinessCore
	transactions   map[int64]*Transaction
	customers      map[int64]*Customer
	competitors    map[int64]*Competitor
	signals        map[int64]*MarketSignal
	plans          map[int64]*GrowthPlan
}

func newStore() *store {
	return &store{
		tenants: map[int64]*Tenant{}, users: map[int64]*User{},
		usersByEmail: map[string]*User{}, sessions: map[string]session{},
		profiles: map[int64]*Profile{}, conversations: map[int64]*Conversation{},
		replies: map[int64]*ReplyDraft{}, content: map[int64]*ContentItem{},
		ads: map[int64]*AdMetric{}, kits: map[int64]*MagicKit{}, decisions: map[int64]*SavedDecision{}, officeTasks: map[int64]*OfficeTask{}, officeCommands: map[int64]*OfficeCommand{},
		business: map[int64]*BusinessCore{}, transactions: map[int64]*Transaction{}, customers: map[int64]*Customer{},
		competitors: map[int64]*Competitor{}, signals: map[int64]*MarketSignal{}, plans: map[int64]*GrowthPlan{},
	}
}
func (s *store) next() int64 { s.seq++; return s.seq }
func (s *store) log(tenantID int64, actor, action, detail string) {
	s.audit = append(s.audit, AuditEntry{s.next(), tenantID, actor, action, detail, time.Now().Unix()})
}

func hashPassword(pw, salt string) string {
	if salt == "" {
		b := make([]byte, 16)
		rand.Read(b)
		salt = hex.EncodeToString(b)
	}
	h := sha256.Sum256([]byte(salt + ":" + pw))
	for i := 0; i < 120000; i++ {
		h = sha256.Sum256(h[:])
	}
	return salt + "$" + hex.EncodeToString(h[:])
}
func checkPassword(pw, stored string) bool {
	parts := strings.SplitN(stored, "$", 2)
	if len(parts) != 2 {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(hashPassword(pw, parts[0])), []byte(stored)) == 1
}
func newToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

type server struct{ st *store }

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
func readJSON(r *http.Request, v any) {
	if r.Body != nil {
		json.NewDecoder(r.Body).Decode(v)
	}
}
func (s *server) auth(r *http.Request) *User {
	tok := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if tok == "" {
		return nil
	}
	s.st.mu.RLock()
	defer s.st.mu.RUnlock()
	sess, ok := s.st.sessions[tok]
	if !ok || sess.expires < time.Now().Unix() {
		return nil
	}
	return s.st.users[sess.userID]
}
func (s *server) require(w http.ResponseWriter, r *http.Request) *User {
	u := s.auth(r)
	if u == nil {
		writeJSON(w, 401, map[string]string{"error": "unauthorized"})
	}
	return u
}

func smartReply(message string, p *Profile) string {
	name := "نشاطنا"
	if p != nil && p.Name != "" {
		name = p.Name
	}
	m := strings.ToLower(message)
	if strings.Contains(m, "سعر") || strings.Contains(m, "بكام") || strings.Contains(m, "price") {
		return fmt.Sprintf("أهلًا بيك في %s، شكرًا لاهتمامك. ابعتلنا تفاصيل طلبك وهنرد عليك بالسعر والعرض المناسب فورًا.", name)
	}
	if strings.Contains(m, "حجز") || strings.Contains(m, "موعد") || strings.Contains(m, "book") {
		return fmt.Sprintf("أهلًا بيك في %s. يسعدنا نحجز لك، ابعتلنا اليوم والساعة المناسبين وهنأكد الحجز.", name)
	}
	return fmt.Sprintf("أهلًا بيك في %s، وصلتنا رسالتك وهنرد عليك بالتفاصيل في أقرب وقت.", name)
}

// magicKitPayload builds the onboarding kit. In production the Python AI
// service enriches this; the Go fallback keeps the contract working offline.
func magicKitPayload(prompt string) (map[string]any, int, error) {
	prompt = strings.TrimSpace(prompt)
	if len([]rune(prompt)) < 8 {
		return nil, 0, fmt.Errorf("اكتب جملة واحدة عن نشاطك، مثال: عيادة أسنان في مدينة نصر بنعمل زراعة وفينير")
	}
	sector, offer, audience, name := "خدمات محلية", "استشارة وحجز", "عملاء محليين بيدوروا على خدمة موثوقة", "نشاطك"
	type sec struct {
		name, offer, audience, fallback string
		keys                            []string
	}
	for _, sc := range []sec{
		{"عيادات", "حجز موعد واستشارة", "مرضى بيدوروا على خدمة موثوقة قريبة منهم", "عيادتك", []string{"عيادة", "أسنان", "اسنان", "تجميل", "ليزر"}},
		{"مطاعم وكافيهات", "طلب وحجز ترابيزة", "ناس عايزة تطلب بسرعة من غير لف", "مطعمك", []string{"مطعم", "كافيه", "برجر", "بيتزا", "قهوة"}},
		{"متاجر وملابس", "شراء وتوصيل", "عملاء بيدوروا على منتج بسعر واضح وتوصيل سريع", "محلك", []string{"محل", "ملابس", "متجر", "هدوم"}},
		{"سيارات", "حجز معاينة أو صيانة", "عملاء بيقارنوا وبيحتاجوا رد سريع وواضح", "معرضك", []string{"سيارات", "عربيات", "معرض"}},
		{"صالونات وسبا", "حجز موعد", "عملاء عايزين يحجزوا بسرعة ويعرفوا السعر", "صالونك", []string{"صالون", "حلاق", "كوافير", "باربر"}},
		{"تعليم ودراسة", "استشارة وحجز", "طلاب وأولياء أمور بيدوروا على ثقة ووضوح", "مركزك", []string{"دراسة", "تعليم", "كورس", "سنتر"}},
	} {
		hit := false
		for _, k := range sc.keys {
			if strings.Contains(prompt, k) {
				hit = true
			}
		}
		if hit {
			sector, offer, audience, name = sc.name, sc.offer, sc.audience, sc.fallback
			break
		}
	}
	city := "مدينتك"
	for _, c := range []string{"القاهرة", "الجيزة", "الإسكندرية", "مدينة نصر", "التجمع", "الشيخ زايد", "المنصورة", "طنطا", "أسيوط", "الرياض", "جدة"} {
		if strings.Contains(prompt, c) {
			city = c
			break
		}
	}
	readiness := 72 + min(20, len([]rune(prompt))/12)
	days := []string{"السبت", "الأحد", "الاثنين", "الثلاثاء", "الأربعاء", "الخميس", "الجمعة"}
	angles := []string{"مشكلة العميل وحلها", "قبل وبعد / نتيجة", "سؤال شائع وإجابته", "عرض الأسبوع", "ثقة وتقييمات", "كواليس الشغل", "دعوة حجز مباشرة"}
	calendar := make([]map[string]string, 7)
	for i := range days {
		calendar[i] = map[string]string{"day": days[i], "angle": angles[i], "channel": "facebook+instagram",
			"caption": fmt.Sprintf("%s عند %s في %s. ابعتلنا واتساب واحجز مكانك، الرد سريع والأسعار واضحة.", angles[i], name, city)}
	}
	kit := map[string]any{
		"prompt": prompt, "generated_in": "seconds", "readiness_score": readiness,
		"profile": map[string]string{"name": name, "sector": sector, "city": city, "offer": offer, "audience": audience, "tone": "عامية مصرية ودودة وواضحة"},
		"landing": map[string]any{
			"headline":    fmt.Sprintf("%s — %s في %s من غير انتظار", name, offer, city),
			"subheadline": fmt.Sprintf("رد سريع على واتساب، أسعار واضحة، وحجز في دقيقة. %s.", audience),
			"cta":         "احجز على واتساب",
			"sections":    []string{"العرض الأساسي", "ليه إحنا", "آراء العملاء", "الأسئلة الشائعة", "احجز دلوقتي"},
			"offer_box":   fmt.Sprintf("عرض أول مرة: %s + متابعة مجانية بعد الخدمة", offer),
		},
		"whatsapp_templates": []map[string]string{
			{"intent": "السعر", "text": fmt.Sprintf("أهلًا بيك في %s 👋 ابعتلنا طلبك بالظبط وهنبعتلك السعر والعرض المناسب على طول.", name)},
			{"intent": "الحجز", "text": fmt.Sprintf("أهلًا بيك في %s. تحب تحجز إمتى؟ ابعتلنا اليوم والساعة وهنأكد حجزك فورًا.", name)},
			{"intent": "المكان", "text": fmt.Sprintf("إحنا في %s. ابعتلنا وهنبعتلك اللوكيشن وأقرب علامة مميزة.", city)},
			{"intent": "متابعة عميل ساكت", "text": fmt.Sprintf("أهلًا بيك، لسه مهتم بـ%s عند %s؟", offer, name)},
			{"intent": "طلب تقييم", "text": fmt.Sprintf("شكرًا لثقتك في %s ❤️ رأيك بيفرق معانا.", name)},
		},
		"content_calendar_7d": calendar,
		"ad_plan": map[string]any{"objective": "رسائل واتساب وحجوزات", "audience": audience + " — " + city,
			"budget_test_egp_per_day": 150, "test_days": 3,
			"angles":  []string{"السعر الواضح", "السرعة والحجز الفوري", "الثقة والتقييمات"},
			"measure": "تكلفة المحادثة والحجز المؤكد، مش اللايكات",
			"rule":    "لا صرف إعلاني بدون موافقة صاحب النشاط"},
		"next_actions": []string{"اعتمد الردود", "انشر صفحة الهبوط", "اربط واتساب الرسمي", "ابدأ اختبار إعلان ٣ أيام بموافقتك"},
		"approval":     "كل حاجة مسودة لحد اعتمادك البشري الصريح",
	}
	return kit, readiness, nil
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	s.v1Routes(mux)
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "service": "growth-os-api", "runtime": "go",
			"database": envOr("DATABASE_URL", "in-memory-fallback"), "cache": envOr("REDIS_URL", "disabled-local"),
			"integrations": "documented-stages-only"})
	})
	mux.HandleFunc("GET /api/plans", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, plans) })

	mux.HandleFunc("POST /api/auth/register", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Email, Password, BusinessName string }
		readJSON(r, &in)
		in.Email = strings.ToLower(strings.TrimSpace(in.Email))
		if !strings.Contains(in.Email, "@") || len(in.Password) < 8 {
			writeJSON(w, 400, map[string]string{"error": "email and 8+ char password required"})
			return
		}
		if in.BusinessName == "" {
			in.BusinessName = "نشاطي"
		}
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		if _, exists := s.st.usersByEmail[in.Email]; exists {
			writeJSON(w, 409, map[string]string{"error": "email already registered"})
			return
		}
		t := &Tenant{s.st.next(), in.BusinessName, "starter", time.Now().Unix()}
		s.st.tenants[t.ID] = t
		u := &User{s.st.next(), t.ID, in.Email, hashPassword(in.Password, ""), "owner"}
		s.st.users[u.ID] = u
		s.st.usersByEmail[in.Email] = u
		s.st.profiles[t.ID] = &Profile{TenantID: t.ID, Name: in.BusinessName}
		s.st.log(t.ID, in.Email, "register", "")
		s.saveLocked()
		writeJSON(w, 201, map[string]int64{"user_id": u.ID, "tenant_id": t.ID})
	})
	mux.HandleFunc("POST /api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Email, Password string }
		readJSON(r, &in)
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		u := s.st.usersByEmail[strings.ToLower(strings.TrimSpace(in.Email))]
		if u == nil || !checkPassword(in.Password, u.PasswordHash) {
			writeJSON(w, 401, map[string]string{"error": "invalid credentials"})
			return
		}
		tok := newToken()
		s.st.sessions[tok] = session{u.ID, time.Now().Add(24 * time.Hour).Unix()}
		writeJSON(w, 200, map[string]string{"token": tok, "role": u.Role})
	})
	mux.HandleFunc("POST /api/magic/demo", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Prompt string }
		readJSON(r, &in)
		kit, _, err := magicKitPayload(in.Prompt)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, kit)
	})

	mux.HandleFunc("GET /api/me", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		s.st.mu.RLock()
		defer s.st.mu.RUnlock()
		writeJSON(w, 200, map[string]any{
			"user":    map[string]any{"id": u.ID, "email": u.Email, "role": u.Role},
			"tenant":  s.st.tenants[u.TenantID],
			"profile": s.st.profiles[u.TenantID],
		})
	})
	mux.HandleFunc("POST /api/profile", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		var p Profile
		readJSON(r, &p)
		p.TenantID = u.TenantID
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		s.st.profiles[u.TenantID] = &p
		s.st.log(u.TenantID, u.Email, "profile_update", "")
		writeJSON(w, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/magic/onboard", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		var in struct{ Prompt string }
		readJSON(r, &in)
		kit, readiness, err := magicKitPayload(in.Prompt)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		raw, _ := json.Marshal(kit)
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		prof := kit["profile"].(map[string]string)
		s.st.profiles[u.TenantID] = &Profile{u.TenantID, prof["name"], prof["sector"], prof["city"], prof["offer"], prof["audience"], prof["tone"]}
		for _, item := range kit["content_calendar_7d"].([]map[string]string) {
			id := s.st.next()
			s.st.content[id] = &ContentItem{id, u.TenantID, item["day"] + " — " + item["angle"], item["caption"], item["channel"], item["day"], "draft"}
		}
		k := &MagicKit{s.st.next(), u.TenantID, in.Prompt, raw, "pending_approval", readiness, time.Now().Unix()}
		s.st.kits[k.ID] = k
		s.st.log(u.TenantID, u.Email, "magic_onboard", strconv.FormatInt(k.ID, 10))
		writeJSON(w, 201, map[string]any{"id": k.ID, "status": k.Status, "kit": kit})
	})
	mux.HandleFunc("GET /api/magic/kit", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		s.st.mu.RLock()
		defer s.st.mu.RUnlock()
		var latest *MagicKit
		for _, k := range s.st.kits {
			if k.TenantID == u.TenantID && (latest == nil || k.ID > latest.ID) {
				latest = k
			}
		}
		if latest == nil {
			writeJSON(w, 404, map[string]string{"error": "no magic kit yet"})
			return
		}
		writeJSON(w, 200, latest)
	})
	mux.HandleFunc("POST /api/magic/approve", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		found := false
		for _, k := range s.st.kits {
			if k.TenantID == u.TenantID && k.Status == "pending_approval" {
				k.Status = "approved"
				found = true
			}
		}
		if !found {
			writeJSON(w, 404, map[string]string{"error": "no pending magic kit"})
			return
		}
		s.st.log(u.TenantID, u.Email, "magic_approved", "")
		writeJSON(w, 200, map[string]any{"ok": true, "status": "approved", "note": "النشر والإرسال الفعلي يحتاج ربط قنوات رسمي معتمد"})
	})

	mux.HandleFunc("GET /api/inbox", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		s.st.mu.RLock()
		defer s.st.mu.RUnlock()
		out := []*Conversation{}
		for _, c := range s.st.conversations {
			if c.TenantID == u.TenantID {
				out = append(out, c)
			}
		}
		sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
		writeJSON(w, 200, out)
	})
	mux.HandleFunc("POST /api/inbox", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		var in struct{ Channel, Customer, Message string }
		readJSON(r, &in)
		if in.Channel == "" {
			in.Channel = "whatsapp"
		}
		if in.Customer == "" {
			in.Customer = "عميل"
		}
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		c := &Conversation{s.st.next(), u.TenantID, in.Channel, in.Customer, in.Message, "new", time.Now().Unix()}
		s.st.conversations[c.ID] = c
		writeJSON(w, 201, map[string]any{"id": c.ID, "status": c.Status})
	})
	mux.HandleFunc("POST /api/inbox/{id}/draft-reply", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		conv := s.st.conversations[id]
		if conv == nil || conv.TenantID != u.TenantID {
			writeJSON(w, 404, map[string]string{"error": "conversation not found in your tenant"})
			return
		}
		d := &ReplyDraft{s.st.next(), u.TenantID, id, smartReply(conv.Message, s.st.profiles[u.TenantID]), "pending_approval", time.Now().Unix()}
		s.st.replies[d.ID] = d
		s.st.log(u.TenantID, u.Email, "reply_drafted", strconv.FormatInt(id, 10))
		writeJSON(w, 201, d)
	})
	mux.HandleFunc("GET /api/replies", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		s.st.mu.RLock()
		defer s.st.mu.RUnlock()
		out := []*ReplyDraft{}
		for _, d := range s.st.replies {
			if d.TenantID == u.TenantID {
				out = append(out, d)
			}
		}
		sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
		writeJSON(w, 200, out)
	})
	mux.HandleFunc("POST /api/replies/{id}/approve", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		d := s.st.replies[id]
		if d == nil || d.TenantID != u.TenantID || d.Status != "pending_approval" {
			writeJSON(w, 404, map[string]string{"error": "draft not found or already decided"})
			return
		}
		d.Status = "approved"
		s.st.log(u.TenantID, u.Email, "reply_approved", strconv.FormatInt(id, 10))
		writeJSON(w, 200, map[string]any{"ok": true, "status": "approved", "note": "الإرسال الفعلي يحتاج ربط قناة رسمي معتمد"})
	})

	mux.HandleFunc("GET /api/content", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		s.st.mu.RLock()
		defer s.st.mu.RUnlock()
		out := []*ContentItem{}
		for _, c := range s.st.content {
			if c.TenantID == u.TenantID {
				out = append(out, c)
			}
		}
		sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
		writeJSON(w, 200, out)
	})
	mux.HandleFunc("POST /api/content", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		var in ContentItem
		readJSON(r, &in)
		if in.Channel == "" {
			in.Channel = "facebook"
		}
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		in.ID, in.TenantID, in.Status = s.st.next(), u.TenantID, "scheduled"
		s.st.content[in.ID] = &in
		writeJSON(w, 201, map[string]any{"id": in.ID, "status": in.Status})
	})
	mux.HandleFunc("POST /api/content/{id}/publish", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		c := s.st.content[id]
		if c == nil || c.TenantID != u.TenantID {
			writeJSON(w, 404, map[string]string{"error": "content not found in your tenant"})
			return
		}
		c.Status = "approved_for_publish"
		s.st.log(u.TenantID, u.Email, "content_approved", strconv.FormatInt(id, 10))
		writeJSON(w, 200, map[string]any{"ok": true, "status": c.Status, "note": "النشر الفعلي يحتاج ربط Meta رسمي معتمد"})
	})

	mux.HandleFunc("POST /api/ads", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		var in AdMetric
		readJSON(r, &in)
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		in.ID, in.TenantID = s.st.next(), u.TenantID
		s.st.ads[in.ID] = &in
		writeJSON(w, 201, map[string]int64{"id": in.ID})
	})
	mux.HandleFunc("GET /api/ads/summary", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		s.st.mu.RLock()
		defer s.st.mu.RUnlock()
		var spend, revenue float64
		var leads, clicks, impressions int64
		campaigns := []*AdMetric{}
		for _, a := range s.st.ads {
			if a.TenantID != u.TenantID {
				continue
			}
			campaigns = append(campaigns, a)
			spend += a.SpendEGP
			revenue += a.RevenueEGP
			leads += a.Leads
			clicks += a.Clicks
			impressions += a.Impressions
		}
		var cpl, ctr, roas any
		if leads > 0 {
			cpl = round2(spend / float64(leads))
		}
		if impressions > 0 {
			ctr = round2(100 * float64(clicks) / float64(impressions))
		}
		if spend > 0 {
			roas = round2(revenue / spend)
		}
		verdict := "راجع الاستهداف والعرض قبل زيادة الميزانية"
		if spend > 0 && revenue > spend {
			verdict = "الإعلانات بتجيب عائد"
		}
		writeJSON(w, 200, map[string]any{"campaigns": campaigns, "spend_egp": spend, "leads": leads,
			"cpl_egp": cpl, "ctr_pct": ctr, "roas": roas, "verdict": verdict})
	})

	mux.HandleFunc("POST /api/decision/demo", func(w http.ResponseWriter, r *http.Request) {
		var in BrandInput
		readJSON(r, &in)
		if err := validateBrand(in); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, buildDecisionReport(in))
	})
	mux.HandleFunc("POST /api/decision", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		var in BrandInput
		readJSON(r, &in)
		if err := validateBrand(in); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		rep := buildDecisionReport(in)
		raw, _ := json.Marshal(rep)
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		d := &SavedDecision{s.st.next(), u.TenantID, in.BrandName, raw, "pending_approval", time.Now().Unix()}
		s.st.decisions[d.ID] = d
		s.st.log(u.TenantID, u.Email, "decision_created", strconv.FormatInt(d.ID, 10))
		writeJSON(w, 201, map[string]any{"id": d.ID, "status": d.Status, "report": rep})
	})
	mux.HandleFunc("GET /api/decision/latest", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		s.st.mu.RLock()
		defer s.st.mu.RUnlock()
		var latest *SavedDecision
		for _, d := range s.st.decisions {
			if d.TenantID == u.TenantID && (latest == nil || d.ID > latest.ID) {
				latest = d
			}
		}
		if latest == nil {
			writeJSON(w, 404, map[string]string{"error": "no decision yet"})
			return
		}
		writeJSON(w, 200, latest)
	})
	for _, action := range []string{"approve", "reject"} {
		action := action
		mux.HandleFunc("POST /api/decision/{id}/"+action, func(w http.ResponseWriter, r *http.Request) {
			u := s.require(w, r)
			if u == nil {
				return
			}
			id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
			s.st.mu.Lock()
			defer s.st.mu.Unlock()
			d := s.st.decisions[id]
			if d == nil || d.TenantID != u.TenantID || d.Status != "pending_approval" {
				writeJSON(w, 404, map[string]string{"error": "decision not found in your tenant or already decided"})
				return
			}
			if action == "approve" {
				d.Status = "approved"
			} else {
				d.Status = "rejected"
			}
			s.st.log(u.TenantID, u.Email, "decision_"+d.Status, strconv.FormatInt(id, 10))
			writeJSON(w, 200, map[string]any{"ok": true, "status": d.Status, "note": "التنفيذ والصرف باعتمادك، خطوة بخطوة وبقياس"})
		})
	}

	mux.HandleFunc("GET /api/office", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		s.st.mu.RLock()
		defer s.st.mu.RUnlock()
		writeJSON(w, 200, s.officeState(u.TenantID, s.st.tenants[u.TenantID].Plan))
	})
	mux.HandleFunc("POST /api/office/demo", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Command string     `json:"command"`
			Brand   BrandInput `json:"brand"`
		}
		readJSON(r, &in)
		if strings.TrimSpace(in.Command) == "" {
			writeJSON(w, 400, map[string]string{"error": "اكتب أمرك للفريق"})
			return
		}
		headline := ""
		if validateBrand(in.Brand) == nil {
			headline = buildDecisionReport(in.Brand).Headline
		}
		tasks := distributeCommand(in.Command, in.Brand.BrandName, headline)
		writeJSON(w, 200, map[string]any{"agents": agentRoster, "tasks": tasks,
			"note": "معاينة: في حسابك كل براند له مكتبه وفريقه وأوامره واعتماداته ضمن باقته"})
	})
	mux.HandleFunc("POST /api/office/command", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		var in struct{ Command string }
		readJSON(r, &in)
		if strings.TrimSpace(in.Command) == "" {
			writeJSON(w, 400, map[string]string{"error": "اكتب أمرك للفريق"})
			return
		}
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		plan := s.st.tenants[u.TenantID].Plan
		_, commandLimit := planLimits(plan)
		used := 0
		for _, c := range s.st.officeCommands {
			if c.TenantID == u.TenantID {
				used++
			}
		}
		if used >= commandLimit {
			writeJSON(w, 403, map[string]string{"error": "وصلت لحد أوامر باقتك الشهر ده — رقّي الباقة عشان أوامر أكتر"})
			return
		}
		headline := ""
		var latestID int64
		for _, d := range s.st.decisions {
			if d.TenantID == u.TenantID && d.ID > latestID {
				latestID = d.ID
				var rep DecisionReport
				if json.Unmarshal(d.Report, &rep) == nil {
					headline = rep.Headline
				}
			}
		}
		brand := ""
		if p := s.st.profiles[u.TenantID]; p != nil {
			brand = p.Name
		}
		cmd := &OfficeCommand{s.st.next(), u.TenantID, in.Command, time.Now().Unix()}
		s.st.officeCommands[cmd.ID] = cmd
		tasks := distributeCommand(in.Command, brand, headline)
		saved := []*OfficeTask{}
		for i := range tasks {
			tasks[i].ID = s.st.next()
			tasks[i].TenantID = u.TenantID
			tasks[i].CommandID = cmd.ID
			t := tasks[i]
			s.st.officeTasks[t.ID] = &t
			saved = append(saved, &t)
		}
		s.st.log(u.TenantID, u.Email, "office_command", in.Command)
		writeJSON(w, 201, map[string]any{"command_id": cmd.ID, "tasks": saved,
			"usage": map[string]any{"commands_used": used + 1, "commands_limit": commandLimit, "plan": plan}})
	})
	for _, action := range []string{"approve", "reject"} {
		action := action
		mux.HandleFunc("POST /api/office/tasks/{id}/"+action, func(w http.ResponseWriter, r *http.Request) {
			u := s.require(w, r)
			if u == nil {
				return
			}
			id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
			s.st.mu.Lock()
			defer s.st.mu.Unlock()
			t := s.st.officeTasks[id]
			if t == nil || t.TenantID != u.TenantID || t.Status != "pending_approval" {
				writeJSON(w, 404, map[string]string{"error": "task not found in your tenant or already decided"})
				return
			}
			if action == "approve" {
				t.Status = "approved"
			} else {
				t.Status = "rejected"
			}
			s.st.log(u.TenantID, u.Email, "office_task_"+t.Status, strconv.FormatInt(id, 10))
			writeJSON(w, 200, map[string]any{"ok": true, "status": t.Status})
		})
	}

	mux.HandleFunc("POST /api/subscription", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		var in struct{ Plan string }
		readJSON(r, &in)
		if _, ok := plans[in.Plan]; !ok {
			writeJSON(w, 400, map[string]string{"error": "unknown plan"})
			return
		}
		if u.Role != "owner" {
			writeJSON(w, 403, map[string]string{"error": "owner only"})
			return
		}
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		s.st.tenants[u.TenantID].Plan = in.Plan
		s.st.log(u.TenantID, u.Email, "plan_change", in.Plan)
		writeJSON(w, 200, map[string]any{"ok": true, "plan": in.Plan, "note": "الدفع الفعلي يحتاج بوابة دفع معتمدة"})
	})
	mux.HandleFunc("GET /api/audit", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		s.st.mu.RLock()
		defer s.st.mu.RUnlock()
		out := []AuditEntry{}
		for _, a := range s.st.audit {
			if a.TenantID == u.TenantID {
				out = append(out, a)
			}
		}
		writeJSON(w, 200, out)
	})
	return cors(mux)
}

func round2(v float64) float64 { return float64(int64(v*100+0.5)) / 100 }
func envOr(key, fallback string) string {
	if os.Getenv(key) != "" {
		return "configured"
	}
	return fallback
}
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", envOr("CORS_ORIGIN", "*"))
		if os.Getenv("CORS_ORIGIN") != "" {
			w.Header().Set("Access-Control-Allow-Origin", os.Getenv("CORS_ORIGIN"))
		}
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &server{newStore()}
	srv.load()
	log.Printf("growth-os api (go) listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, srv.routes()))
}
