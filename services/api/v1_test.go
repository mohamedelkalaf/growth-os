package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func v1call(t *testing.T, h http.Handler, method, path, token string, body any) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if s, ok := body.(string); ok {
			buf.WriteString(s)
		} else {
			json.NewEncoder(&buf).Encode(body)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}
func v1RegisterLogin(t *testing.T, h http.Handler, email string) string {
	t.Helper()
	code, _ := v1call(t, h, "POST", "/api/auth/register", "", map[string]string{"Email": email, "Password": "password123", "BusinessName": "نور ماركتس"})
	if code != 201 {
		t.Fatalf("register %d", code)
	}
	code, out := v1call(t, h, "POST", "/api/auth/login", "", map[string]string{"Email": email, "Password": "password123"})
	if code != 200 {
		t.Fatalf("login %d", code)
	}
	return out["token"].(string)
}

func TestV1ImportKPIIsolationPlanFlow(t *testing.T) {
	os.Setenv("DATA_FILE", filepath.Join(t.TempDir(), "data.json"))
	srv := &server{newStore()}
	h := srv.routes()
	tok := v1RegisterLogin(t, h, "owner@example.com")
	code, out := v1call(t, h, "POST", "/api/v1/import/transactions", tok,
		"date,branch,product,channel,customer_id,revenue,cogs,orders,marketing_spend,leads,qualified_leads\n"+
			"2026-12-01,مدينة نصر,أ,facebook,c1,100000,60000,500,10000,1000,800\n"+
			"2026-12-02,التجمع,أ,tiktok,c2,20000,12000,100,15000,900,500\n")
	if code != 200 || out["imported"].(float64) != 2 {
		t.Fatalf("import %d %v", code, out)
	}
	call(t, h, "POST", "/api/v1/import/customers", tok,
		"id,name,branch,segment,last_purchase,orders,revenue\nc9,عميل نائم,مدينة نصر,vip,2026-01-01,5,50000\n")
	code, ov := v1call(t, h, "GET", "/api/v1/overview", tok, nil)
	if code != 200 {
		t.Fatalf("overview %d", code)
	}
	kpis := ov["kpis"].([]any)
	rev := kpis[0].(map[string]any)
	if rev["value"].(float64) != 120000 || rev["source"] == "" || rev["formula"] == "" {
		t.Fatalf("kpi %+v", rev)
	}
	// Radar finds dormant + losing channel, convert to plan, approve, measure.
	req := httptest.NewRequest("GET", "/api/v1/radar", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var opps []map[string]any
	json.Unmarshal(rec.Body.Bytes(), &opps)
	if len(opps) < 2 {
		t.Fatalf("opps %v", opps)
	}
	code, plan := v1call(t, h, "POST", "/api/v1/plans", tok, map[string]any{"opportunity_id": opps[0]["id"], "owner": "مدير التسويق"})
	if code != 201 || plan["status"] != "pending_approval" {
		t.Fatalf("plan %d %v", code, plan)
	}
	planID := int(plan["id"].(float64))
	code, _ = v1call(t, h, "POST", "/api/v1/plans/"+v1Itoa(planID)+"/measure", tok, map[string]any{"actual_revenue_egp": 130000})
	if code != 409 {
		t.Fatalf("measure before approve should 409, got %d", code)
	}
	code, _ = v1call(t, h, "POST", "/api/v1/plans/"+v1Itoa(planID)+"/approve", tok, nil)
	if code != 200 {
		t.Fatalf("approve %d", code)
	}
	code, measured := v1call(t, h, "POST", "/api/v1/plans/"+v1Itoa(planID)+"/measure", tok,
		map[string]any{"actual_revenue_egp": 135000, "actual_cost_egp": 2000})
	if code != 200 || measured["delta_egp"].(float64) != 15000 || measured["net_egp"].(float64) != 13000 {
		t.Fatalf("measure %d %v", code, measured)
	}
	// Tenant isolation: second tenant sees no data, cannot approve first plan.
	tok2 := v1RegisterLogin(t, h, "other@example.com")
	_, ov2 := v1call(t, h, "GET", "/api/v1/overview", tok2, nil)
	if ov2["transactions"].(float64) != 0 {
		t.Fatalf("isolation leak %v", ov2)
	}
	code, _ = v1call(t, h, "POST", "/api/v1/plans/"+v1Itoa(planID)+"/approve", tok2, nil)
	if code != 404 {
		t.Fatalf("cross-tenant approve %d", code)
	}
	// Persistence: reload from disk keeps tenant data.
	srv2 := &server{newStore()}
	srv2.load()
	if len(srv2.st.transactions) != 2 {
		t.Fatalf("persistence %d", len(srv2.st.transactions))
	}
}
func v1Itoa(i int) string { return strconv.Itoa(i) }
