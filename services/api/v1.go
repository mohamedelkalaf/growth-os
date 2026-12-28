package main

// Growth OS v1 — first real release.
// Five connected modules on one Business Digital Twin:
// Business Core, Market Intelligence, Competitor Intelligence,
// Growth Opportunity Radar, Growth Planner.
// All KPIs are computed from data the tenant imported (CSV/Excel-as-CSV).
// No external integration is simulated: Meta/Google/WhatsApp are later phases.

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Transaction struct {
	ID             int64   `json:"id"`
	TenantID       int64   `json:"tenant_id"`
	Date           string  `json:"date"`
	Branch         string  `json:"branch"`
	Product        string  `json:"product"`
	Channel        string  `json:"channel"`
	CustomerID     string  `json:"customer_id"`
	Revenue        float64 `json:"revenue_egp"`
	COGS           float64 `json:"cogs_egp"`
	Orders         float64 `json:"orders"`
	MarketingSpend float64 `json:"marketing_spend_egp"`
	Leads          float64 `json:"leads"`
	QualifiedLeads float64 `json:"qualified_leads"`
	Source         string  `json:"source"`
}
type Customer struct {
	ID           int64   `json:"id"`
	TenantID     int64   `json:"tenant_id"`
	ExternalID   string  `json:"external_id"`
	Name         string  `json:"name"`
	Branch       string  `json:"branch"`
	Segment      string  `json:"segment"`
	LastPurchase string  `json:"last_purchase"`
	Orders       float64 `json:"orders"`
	Revenue      float64 `json:"revenue_egp"`
}
type Competitor struct {
	ID       int64   `json:"id"`
	TenantID int64   `json:"tenant_id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price_egp"`
	Rating   float64 `json:"rating"`
	Reviews  float64 `json:"reviews"`
	Offer    string  `json:"offer"`
	Source   string  `json:"source"`
	Date     string  `json:"date"`
}
type MarketSignal struct {
	ID         int64   `json:"id"`
	TenantID   int64   `json:"tenant_id"`
	Title      string  `json:"title"`
	Finding    string  `json:"finding"`
	Evidence   string  `json:"evidence"`
	Source     string  `json:"source"`
	Date       string  `json:"date"`
	Confidence float64 `json:"confidence"`
	Impact     string  `json:"impact"`
	Action     string  `json:"recommended_action"`
}
type Opportunity struct {
	ID              string   `json:"id"`
	Title           string   `json:"title"`
	Problem         string   `json:"problem"`
	Evidence        []string `json:"evidence"`
	Sources         []string `json:"sources"`
	Confidence      float64  `json:"confidence"`
	ImpactEGP       float64  `json:"estimated_impact_egp"`
	Effort          string   `json:"effort"`
	Priority        int      `json:"priority"`
	Recommended     string   `json:"recommended_action"`
	TimeframeDays   int      `json:"timeframe_days"`
	Status          string   `json:"status"`
	BaselineRevenue float64  `json:"baseline_revenue_egp"`
	BudgetEGP       float64  `json:"suggested_budget_egp"`
}
type PlanTask struct {
	Title   string `json:"title"`
	Owner   string `json:"owner"`
	DueDays int    `json:"due_days"`
	Measure string `json:"measure"`
	Status  string `json:"status"`
}
type GrowthPlan struct {
	ID              int64      `json:"id"`
	TenantID        int64      `json:"tenant_id"`
	OpportunityID   string     `json:"opportunity_id"`
	Title           string     `json:"title"`
	Objective       string     `json:"objective"`
	Owner           string     `json:"owner"`
	BudgetEGP       float64    `json:"budget_egp"`
	Status          string     `json:"status"` // pending_approval | approved | measuring | completed
	Tasks           []PlanTask `json:"tasks"`
	BaselineRevenue float64    `json:"baseline_revenue_egp"`
	ExpectedImpact  float64    `json:"expected_impact_egp"`
	ActualRevenue   float64    `json:"actual_revenue_egp,omitempty"`
	ActualCost      float64    `json:"actual_cost_egp,omitempty"`
	CreatedAt       int64      `json:"created_at"`
	ApprovedBy      string     `json:"approved_by,omitempty"`
}
type BusinessCore struct {
	TenantID int64    `json:"tenant_id"`
	Name     string   `json:"name"`
	Sector   string   `json:"sector"`
	City     string   `json:"city"`
	Branches []string `json:"branches"`
	Products []string `json:"products"`
	Goals    []string `json:"goals"`
}

// ---- persistence (JSON file; PostgreSQL schema in infra/migrations) ----
type snapshot struct {
	Seq         int64                   `json:"seq"`
	Tenants     map[int64]*Tenant       `json:"tenants"`
	Users       map[int64]*User         `json:"users"`
	UsersByMail map[string]int64        `json:"users_by_email"`
	Profiles    map[int64]*Profile      `json:"profiles"`
	Business    map[int64]*BusinessCore `json:"business"`
	Tx          map[int64]*Transaction  `json:"transactions"`
	Customers   map[int64]*Customer     `json:"customers"`
	Competitors map[int64]*Competitor   `json:"competitors"`
	Signals     map[int64]*MarketSignal `json:"signals"`
	Plans       map[int64]*GrowthPlan   `json:"plans"`
	Audit       []AuditEntry            `json:"audit"`
}

func dataFile() string {
	if v := os.Getenv("DATA_FILE"); v != "" {
		return v
	}
	return "growth-os-data.json"
}
func (s *server) saveLocked() {
	snap := snapshot{s.st.seq, s.st.tenants, s.st.users, map[string]int64{}, s.st.profiles,
		s.st.business, s.st.transactions, s.st.customers, s.st.competitors, s.st.signals, s.st.plans, s.st.audit}
	for mail, u := range s.st.usersByEmail {
		snap.UsersByMail[mail] = u.ID
	}
	b, err := json.Marshal(snap)
	if err == nil {
		_ = os.WriteFile(dataFile(), b, 0o600)
	}
}
func (s *server) load() {
	b, err := os.ReadFile(dataFile())
	if err != nil {
		return
	}
	var snap snapshot
	if json.Unmarshal(b, &snap) != nil {
		return
	}
	s.st.seq = snap.Seq
	if snap.Tenants != nil {
		s.st.tenants = snap.Tenants
	}
	if snap.Users != nil {
		s.st.users = snap.Users
	}
	for mail, id := range snap.UsersByMail {
		if u := s.st.users[id]; u != nil {
			s.st.usersByEmail[mail] = u
		}
	}
	if snap.Profiles != nil {
		s.st.profiles = snap.Profiles
	}
	if snap.Business != nil {
		s.st.business = snap.Business
	}
	if snap.Tx != nil {
		s.st.transactions = snap.Tx
	}
	if snap.Customers != nil {
		s.st.customers = snap.Customers
	}
	if snap.Competitors != nil {
		s.st.competitors = snap.Competitors
	}
	if snap.Signals != nil {
		s.st.signals = snap.Signals
	}
	if snap.Plans != nil {
		s.st.plans = snap.Plans
	}
	s.st.audit = snap.Audit
}

// ---- CSV import ----
var aliases = map[string]string{
	"date": "date", "التاريخ": "date", "branch": "branch", "الفرع": "branch",
	"product": "product", "المنتج": "product", "channel": "channel", "القناة": "channel",
	"customer_id": "customer_id", "revenue": "revenue", "revenue_egp": "revenue", "الإيراد": "revenue", "المبيعات": "revenue",
	"cogs": "cogs", "cogs_egp": "cogs", "التكلفة": "cogs", "orders": "orders", "الطلبات": "orders",
	"marketing_spend": "marketing_spend", "marketing_spend_egp": "marketing_spend", "مصروف_التسويق": "marketing_spend",
	"leads": "leads", "qualified_leads": "qualified_leads",
	"id": "external_id", "external_id": "external_id", "name": "name", "الاسم": "name",
	"segment": "segment", "الشريحة": "segment", "last_purchase": "last_purchase", "آخر_شراء": "last_purchase",
	"price": "price", "price_egp": "price", "السعر": "price", "rating": "rating", "التقييم": "rating",
	"reviews": "reviews", "offer": "offer", "العرض": "offer", "source": "source", "المصدر": "source",
	"title": "title", "finding": "finding", "evidence": "evidence", "confidence": "confidence",
	"impact": "impact", "action": "action", "recommended_action": "action",
}

func parseCSV(body []byte) ([]map[string]string, error) {
	r := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(body), "\ufeff")))
	r.TrimLeadingSpace = true
	rows, err := r.ReadAll()
	if err != nil || len(rows) < 2 {
		return nil, fmt.Errorf("CSV يحتاج صف عناوين وصف بيانات واحد على الأقل")
	}
	head := make([]string, len(rows[0]))
	for i, h := range rows[0] {
		k := strings.ToLower(strings.TrimSpace(h))
		if a, ok := aliases[k]; ok {
			k = a
		}
		head[i] = k
	}
	out := []map[string]string{}
	for _, row := range rows[1:] {
		m := map[string]string{}
		empty := true
		for i, v := range row {
			if i < len(head) {
				m[head[i]] = strings.TrimSpace(v)
				if strings.TrimSpace(v) != "" {
					empty = false
				}
			}
		}
		if !empty {
			out = append(out, m)
		}
	}
	return out, nil
}
func csvNum(m map[string]string, k string) float64 {
	v, _ := strconv.ParseFloat(strings.ReplaceAll(m[k], ",", ""), 64)
	return v
}
func canWrite(u *User) bool   { return u.Role == "owner" || u.Role == "admin" || u.Role == "analyst" }
func canApprove(u *User) bool { return u.Role == "owner" || u.Role == "admin" }

func (s *server) tenantTx(tid int64) []*Transaction {
	out := []*Transaction{}
	for _, t := range s.st.transactions {
		if t.TenantID == tid {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out
}

type KPI struct {
	Key        string             `json:"key"`
	Label      string             `json:"label"`
	Value      float64            `json:"value"`
	Unit       string             `json:"unit"`
	Formula    string             `json:"formula"`
	Source     string             `json:"source"`
	Verified   bool               `json:"verified"`
	Confidence float64            `json:"confidence"`
	Components map[string]float64 `json:"components"`
}

func computeKPIs(tx []*Transaction, customers int) []KPI {
	var rev, cogs, spend, orders, leads, qualified float64
	cust := map[string]bool{}
	for _, t := range tx {
		rev += t.Revenue
		cogs += t.COGS
		spend += t.MarketingSpend
		orders += t.Orders
		leads += t.Leads
		qualified += t.QualifiedLeads
		if t.CustomerID != "" {
			cust[t.CustomerID] = true
		}
	}
	profit := rev - cogs
	div := func(a, b float64) float64 {
		if b == 0 {
			return 0
		}
		return math.Round(a/b*100) / 100
	}
	src := "بيانات مستوردة من العميل (CSV) — " + strconv.Itoa(len(tx)) + " سجل معاملة"
	mk := func(key, label string, v float64, unit, formula string, comp map[string]float64) KPI {
		return KPI{key, label, math.Round(v*100) / 100, unit, formula, src, true, 0.95, comp}
	}
	return []KPI{
		mk("revenue", "الإيرادات", rev, "EGP", "مجموع صافي إيراد المعاملات المستوردة", map[string]float64{"transactions": float64(len(tx))}),
		mk("gross_profit", "الربح الإجمالي", profit, "EGP", "Revenue − COGS", map[string]float64{"revenue": rev, "cogs": cogs}),
		mk("gross_margin", "هامش الربح الإجمالي", div(profit*100, rev), "%", "Gross Profit / Revenue × 100", map[string]float64{"gross_profit": profit, "revenue": rev}),
		mk("marketing_spend", "مصروف التسويق", spend, "EGP", "مجموع مصروف التسويق في المعاملات", map[string]float64{}),
		mk("roas", "ROAS", div(rev, spend), "x", "Attributed Revenue / Ad Spend", map[string]float64{"revenue": rev, "spend": spend}),
		mk("roi", "ROI على الربح", div((profit-spend)*100, spend), "%", "(Gross Profit − Marketing Spend) / Marketing Spend × 100", map[string]float64{"gross_profit": profit, "spend": spend}),
		mk("aov", "متوسط الفاتورة", div(rev, orders), "EGP", "Revenue / Orders", map[string]float64{"revenue": rev, "orders": orders}),
		mk("cac", "تكلفة اكتساب العميل CAC", div(spend, float64(max(customers, len(cust)))), "EGP", "Marketing Spend / Customers", map[string]float64{"spend": spend, "customers": float64(max(customers, len(cust)))}),
		mk("conversion", "نسبة التحويل", div(orders*100, qualified), "%", "Orders / Qualified Leads × 100", map[string]float64{"orders": orders, "qualified_leads": qualified, "leads": leads}),
	}
}

func (s *server) opportunities(u *User) []Opportunity {
	tx := s.tenantTx(u.TenantID)
	opps := []Opportunity{}
	if len(tx) == 0 {
		return opps
	}
	var rev, spend float64
	branchRev := map[string]float64{}
	channel := map[string][2]float64{}
	for _, t := range tx {
		rev += t.Revenue
		spend += t.MarketingSpend
		branchRev[t.Branch] += t.Revenue
		c := channel[t.Channel]
		c[0] += t.Revenue
		c[1] += t.MarketingSpend
		channel[t.Channel] = c
	}
	// Dormant customers
	dormant, dormantRev := 0, 0.0
	cutoff := time.Now().AddDate(0, 0, -60)
	for _, c := range s.st.customers {
		if c.TenantID != u.TenantID {
			continue
		}
		if d, err := time.Parse("2006-01-02", c.LastPurchase); err == nil && d.Before(cutoff) {
			dormant++
			dormantRev += c.Revenue
		}
	}
	if dormant > 0 {
		impact := math.Round(dormantRev * 0.08)
		opps = append(opps, Opportunity{"dormant-customers", "إعادة تنشيط العملاء النائمين",
			fmt.Sprintf("%d عميل لم يشتروا منذ أكثر من ٦٠ يومًا", dormant),
			[]string{fmt.Sprintf("%d عميل نائم بإيراد تاريخي %.0f ج", dormant, dormantRev), "افتراض استرجاع ٨٪ من الإيراد التاريخي — تقدير موثق الافتراض"},
			[]string{"قاعدة العملاء المستوردة"}, 0.7, impact, "منخفض", 90,
			"رسائل إعادة تنشيط مقسمة بشرائح، بموافقة بشرية قبل الإرسال", 14, "open", rev, math.Round(impact * 0.05)})
	}
	// Weakest branch vs average
	if len(branchRev) > 1 {
		avg := rev / float64(len(branchRev))
		weak, weakRev := "", math.MaxFloat64
		for b, v := range branchRev {
			if v < weakRev {
				weak, weakRev = b, v
			}
		}
		if weakRev < avg*0.75 {
			impact := math.Round((avg - weakRev) * 0.5)
			opps = append(opps, Opportunity{"weak-branch", "رفع أداء فرع " + weak,
				fmt.Sprintf("إيراد الفرع %.0f ج مقابل متوسط فروع %.0f ج", weakRev, avg),
				[]string{fmt.Sprintf("فجوة %.0f ج عن المتوسط", avg-weakRev), "افتراض إغلاق نصف الفجوة خلال فترة الخطة"},
				[]string{"معاملات الفروع المستوردة"}, 0.75, impact, "متوسط", 80,
				"تشخيص سبب الفجوة (طلب/تشغيل/تسويق محلي) ثم خطة فرع محددة", 30, "open", rev, math.Round(impact * 0.08)})
		}
	}
	// Losing channel
	for ch, c := range channel {
		if c[1] > 0 && c[0]/c[1] < 1.5 {
			opps = append(opps, Opportunity{"channel-" + ch, "إيقاف هدر قناة " + ch,
				fmt.Sprintf("ROAS القناة %.2f فقط (إيراد %.0f / صرف %.0f)", c[0]/c[1], c[0], c[1]),
				[]string{"ROAS أقل من حد 1.5 المعتمد في النظام"},
				[]string{"معاملات القنوات المستوردة"}, 0.85, math.Round(c[1] * 0.5), "منخفض", 85,
				"خفض أو إيقاف القناة وتحويل الميزانية لقناة رابحة — بموافقة بشرية قبل أي صرف", 7, "open", rev, 0})
		}
	}
	// Competitor price gap
	compN, compPrice := 0, 0.0
	for _, c := range s.st.competitors {
		if c.TenantID == u.TenantID && c.Price > 0 {
			compN++
			compPrice += c.Price
		}
	}
	if compN > 0 {
		avgPrice := compPrice / float64(compN)
		opps = append(opps, Opportunity{"competitor-gap", "فجوة سعرية مقابل المنافسين",
			fmt.Sprintf("متوسط سعر %d منافس = %.0f ج", compN, avgPrice),
			[]string{"أسعار منافسين مستوردة بمصدر وتاريخ لكل سجل"},
			[]string{"وحدة المنافسين"}, 0.65, math.Round(rev * 0.03), "متوسط", 60,
			"مراجعة التسعير والعرض مقابل متوسط السوق قبل أي تغيير سعر", 21, "open", rev, math.Round(rev * 0.005)})
	}
	sort.Slice(opps, func(i, j int) bool { return opps[i].Priority > opps[j].Priority })
	return opps
}

func (s *server) v1Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/business", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		if !canWrite(u) {
			writeJSON(w, 403, map[string]string{"error": "forbidden"})
			return
		}
		var in BusinessCore
		readJSON(r, &in)
		in.TenantID = u.TenantID
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		s.st.business[u.TenantID] = &in
		if p := s.st.profiles[u.TenantID]; p != nil {
			p.Name, p.Sector, p.City = in.Name, in.Sector, in.City
		}
		s.st.log(u.TenantID, u.Email, "business_core_update", in.Name)
		s.saveLocked()
		writeJSON(w, 200, in)
	})
	mux.HandleFunc("POST /api/v1/team", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		if u.Role != "owner" {
			writeJSON(w, 403, map[string]string{"error": "owner only"})
			return
		}
		var in struct{ Email, Password, Role string }
		readJSON(r, &in)
		in.Email = strings.ToLower(strings.TrimSpace(in.Email))
		if in.Role != "admin" && in.Role != "analyst" && in.Role != "viewer" {
			in.Role = "viewer"
		}
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		if _, exists := s.st.usersByEmail[in.Email]; exists || len(in.Password) < 8 {
			writeJSON(w, 400, map[string]string{"error": "email exists or password < 8"})
			return
		}
		nu := &User{s.st.next(), u.TenantID, in.Email, hashPassword(in.Password, ""), in.Role}
		s.st.users[nu.ID] = nu
		s.st.usersByEmail[in.Email] = nu
		s.st.log(u.TenantID, u.Email, "team_add", in.Email+" "+in.Role)
		s.saveLocked()
		writeJSON(w, 201, map[string]any{"user_id": nu.ID, "role": nu.Role})
	})
	mux.HandleFunc("POST /api/v1/import/{kind}", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		if !canWrite(u) {
			writeJSON(w, 403, map[string]string{"error": "forbidden"})
			return
		}
		body, _ := io.ReadAll(io.LimitReader(r.Body, 10<<20))
		var payload struct {
			CSV string `json:"csv"`
		}
		if json.Unmarshal(body, &payload) == nil && payload.CSV != "" {
			body = []byte(payload.CSV)
		}
		rows, err := parseCSV(body)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		kind := r.PathValue("kind")
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		imported, errs := 0, []string{}
		for i, m := range rows {
			switch kind {
			case "transactions":
				if csvNum(m, "revenue") == 0 && m["revenue"] == "" {
					errs = append(errs, fmt.Sprintf("صف %d: revenue مطلوب", i+2))
					continue
				}
				t := &Transaction{s.st.next(), u.TenantID, m["date"], m["branch"], m["product"], m["channel"], m["customer_id"],
					csvNum(m, "revenue"), csvNum(m, "cogs"), csvNum(m, "orders"), csvNum(m, "marketing_spend"), csvNum(m, "leads"), csvNum(m, "qualified_leads"), "csv-import"}
				s.st.transactions[t.ID] = t
			case "customers":
				c := &Customer{s.st.next(), u.TenantID, m["external_id"], m["name"], m["branch"], m["segment"], m["last_purchase"], csvNum(m, "orders"), csvNum(m, "revenue")}
				s.st.customers[c.ID] = c
			case "competitors":
				if m["name"] == "" || m["source"] == "" {
					errs = append(errs, fmt.Sprintf("صف %d: name و source مطلوبان", i+2))
					continue
				}
				c := &Competitor{s.st.next(), u.TenantID, m["name"], csvNum(m, "price"), csvNum(m, "rating"), csvNum(m, "reviews"), m["offer"], m["source"], m["date"]}
				s.st.competitors[c.ID] = c
			case "market":
				if m["title"] == "" || m["source"] == "" || m["evidence"] == "" {
					errs = append(errs, fmt.Sprintf("صف %d: title و evidence و source مطلوبة", i+2))
					continue
				}
				conf := csvNum(m, "confidence")
				if conf > 1 {
					conf = conf / 100
				}
				ms := &MarketSignal{s.st.next(), u.TenantID, m["title"], m["finding"], m["evidence"], m["source"], m["date"], conf, m["impact"], m["action"]}
				s.st.signals[ms.ID] = ms
			default:
				writeJSON(w, 400, map[string]string{"error": "unknown kind"})
				return
			}
			imported++
		}
		s.st.log(u.TenantID, u.Email, "import_"+kind, strconv.Itoa(imported))
		s.saveLocked()
		writeJSON(w, 200, map[string]any{"imported": imported, "errors": errs})
	})
	mux.HandleFunc("GET /api/v1/overview", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		s.st.mu.RLock()
		defer s.st.mu.RUnlock()
		tx := s.tenantTx(u.TenantID)
		custN := 0
		for _, c := range s.st.customers {
			if c.TenantID == u.TenantID {
				custN++
			}
		}
		branches := map[string]map[string]float64{}
		trend := map[string]float64{}
		for _, t := range tx {
			b := branches[t.Branch]
			if b == nil {
				b = map[string]float64{}
				branches[t.Branch] = b
			}
			b["revenue"] += t.Revenue
			b["profit"] += t.Revenue - t.COGS
			b["orders"] += t.Orders
			trend[t.Date] += t.Revenue
		}
		writeJSON(w, 200, map[string]any{
			"business": s.st.business[u.TenantID], "kpis": computeKPIs(tx, custN),
			"branches": branches, "trend": trend, "transactions": len(tx), "customers": custN,
			"data_source": "بيانات العميل المستوردة فقط — لا أرقام مثال",
			"cycle":       []string{"Intelligence", "Decision", "Execution", "Measurement", "Learning"},
		})
	})
	mux.HandleFunc("GET /api/v1/market", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		s.st.mu.RLock()
		defer s.st.mu.RUnlock()
		out := []*MarketSignal{}
		for _, v := range s.st.signals {
			if v.TenantID == u.TenantID {
				out = append(out, v)
			}
		}
		writeJSON(w, 200, out)
	})
	mux.HandleFunc("GET /api/v1/competitors", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		s.st.mu.RLock()
		defer s.st.mu.RUnlock()
		out := []*Competitor{}
		for _, v := range s.st.competitors {
			if v.TenantID == u.TenantID {
				out = append(out, v)
			}
		}
		writeJSON(w, 200, out)
	})
	mux.HandleFunc("GET /api/v1/radar", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		s.st.mu.RLock()
		defer s.st.mu.RUnlock()
		writeJSON(w, 200, s.opportunities(u))
	})
	mux.HandleFunc("POST /api/v1/plans", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		if !canWrite(u) {
			writeJSON(w, 403, map[string]string{"error": "forbidden"})
			return
		}
		var in struct {
			OpportunityID string  `json:"opportunity_id"`
			Title         string  `json:"title"`
			Owner         string  `json:"owner"`
			BudgetEGP     float64 `json:"budget_egp"`
		}
		readJSON(r, &in)
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		var opp *Opportunity
		for _, o := range s.opportunities(u) {
			if o.ID == in.OpportunityID {
				oo := o
				opp = &oo
			}
		}
		if opp == nil && in.Title == "" {
			writeJSON(w, 400, map[string]string{"error": "opportunity_id أو title مطلوب"})
			return
		}
		title, objective, baseline, impact, budget := in.Title, "", 0.0, 0.0, in.BudgetEGP
		if opp != nil {
			title, objective, baseline, impact = opp.Title, opp.Recommended, opp.BaselineRevenue, opp.ImpactEGP
			if budget == 0 {
				budget = opp.BudgetEGP
			}
		}
		if in.Owner == "" {
			in.Owner = u.Email
		}
		plan := &GrowthPlan{s.st.next(), u.TenantID, in.OpportunityID, title, objective, in.Owner, budget,
			"pending_approval",
			[]PlanTask{{"اعتماد الخطة والميزانية", "owner", 1, "موافقة بشرية موثقة", "pending"},
				{"تنفيذ الخطوة الأولى", in.Owner, 3, "إنجاز المهمة", "pending"},
				{"قياس قبل/بعد وتسجيل النتيجة", "analyst", 14, "إيراد فعلي مقابل خط الأساس", "pending"}},
			baseline, impact, 0, 0, time.Now().Unix(), ""}
		s.st.plans[plan.ID] = plan
		s.st.log(u.TenantID, u.Email, "plan_create", title)
		s.saveLocked()
		writeJSON(w, 201, plan)
	})
	mux.HandleFunc("GET /api/v1/plans", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		s.st.mu.RLock()
		defer s.st.mu.RUnlock()
		out := []*GrowthPlan{}
		for _, p := range s.st.plans {
			if p.TenantID == u.TenantID {
				out = append(out, p)
			}
		}
		sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
		writeJSON(w, 200, out)
	})
	mux.HandleFunc("POST /api/v1/plans/{id}/approve", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		if !canApprove(u) {
			writeJSON(w, 403, map[string]string{"error": "الاعتماد للمالك أو الأدمن فقط — لا صرف/نشر/إرسال بدون موافقة بشرية"})
			return
		}
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		p := s.st.plans[id]
		if p == nil || p.TenantID != u.TenantID {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		p.Status = "approved"
		p.ApprovedBy = u.Email
		p.Tasks[0].Status = "done"
		s.st.log(u.TenantID, u.Email, "plan_approve", p.Title)
		s.saveLocked()
		writeJSON(w, 200, p)
	})
	mux.HandleFunc("POST /api/v1/plans/{id}/measure", func(w http.ResponseWriter, r *http.Request) {
		u := s.require(w, r)
		if u == nil {
			return
		}
		var in struct {
			ActualRevenue float64 `json:"actual_revenue_egp"`
			ActualCost    float64 `json:"actual_cost_egp"`
		}
		readJSON(r, &in)
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		s.st.mu.Lock()
		defer s.st.mu.Unlock()
		p := s.st.plans[id]
		if p == nil || p.TenantID != u.TenantID {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		if p.Status != "approved" && p.Status != "measuring" {
			writeJSON(w, 409, map[string]string{"error": "الخطة لازم تتعتمد قبل القياس"})
			return
		}
		p.ActualRevenue, p.ActualCost, p.Status = in.ActualRevenue, in.ActualCost, "completed"
		s.st.log(u.TenantID, u.Email, "plan_measure", p.Title)
		s.saveLocked()
		writeJSON(w, 200, map[string]any{"plan": p,
			"before_revenue_egp": p.BaselineRevenue, "after_revenue_egp": p.ActualRevenue,
			"delta_egp": p.ActualRevenue - p.BaselineRevenue, "cost_egp": p.ActualCost,
			"net_egp": (p.ActualRevenue - p.BaselineRevenue) - p.ActualCost})
	})
}
