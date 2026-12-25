package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func call(t *testing.T, h http.Handler, method, path, token string, body any) (int, map[string]any) {
	t.Helper()
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(method, path, bytes.NewReader(raw))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	json.NewDecoder(rec.Body).Decode(&out)
	return rec.Code, out
}
func registerLogin(t *testing.T, h http.Handler, email string) string {
	t.Helper()
	code, _ := call(t, h, "POST", "/api/auth/register", "", map[string]string{
		"email": email, "password": "password123", "business_name": "عيادة النور"})
	if code != 201 {
		t.Fatalf("register %s: %d", email, code)
	}
	code, out := call(t, h, "POST", "/api/auth/login", "", map[string]string{
		"email": email, "password": "password123"})
	if code != 200 {
		t.Fatalf("login %s: %d", email, code)
	}
	return out["token"].(string)
}

func TestFullFlowAndTenantIsolation(t *testing.T) {
	h := (&server{newStore()}).routes()
	if code, _ := call(t, h, "GET", "/api/health", "", nil); code != 200 {
		t.Fatalf("health %d", code)
	}
	if code, _ := call(t, h, "GET", "/api/me", "", nil); code != 401 {
		t.Fatalf("unauthenticated should be 401, got %d", code)
	}
	tokA := registerLogin(t, h, "a@example.com")
	tokB := registerLogin(t, h, "b@example.com")

	code, kit := call(t, h, "POST", "/api/magic/onboard", tokA, map[string]string{
		"prompt": "عيادة أسنان في مدينة نصر بنعمل زراعة وفينير"})
	if code != 201 || kit["status"] != "pending_approval" {
		t.Fatalf("magic onboard: %d %v", code, kit)
	}
	if code, _ := call(t, h, "POST", "/api/magic/approve", tokA, nil); code != 200 {
		t.Fatalf("magic approve %d", code)
	}

	code, conv := call(t, h, "POST", "/api/inbox", tokA, map[string]string{
		"channel": "whatsapp", "customer": "أحمد", "message": "بكام زراعة الأسنان؟"})
	if code != 201 {
		t.Fatalf("inbox create %d", code)
	}
	convID := int64(conv["id"].(float64))
	// Tenant B must not see or act on tenant A's conversation.
	if code, _ := call(t, h, "POST", "/api/inbox/"+itoa(convID)+"/draft-reply", tokB, nil); code != 404 {
		t.Fatalf("cross-tenant draft should be 404, got %d", code)
	}
	code, draft := call(t, h, "POST", "/api/inbox/"+itoa(convID)+"/draft-reply", tokA, nil)
	if code != 201 || draft["status"] != "pending_approval" {
		t.Fatalf("draft: %d %v", code, draft)
	}
	draftID := int64(draft["id"].(float64))
	if code, _ := call(t, h, "POST", "/api/replies/"+itoa(draftID)+"/approve", tokA, nil); code != 200 {
		t.Fatalf("reply approve %d", code)
	}

	if code, _ := call(t, h, "POST", "/api/content", tokA, map[string]any{
		"title": "عرض", "body": "نص", "channel": "facebook", "scheduled_at": "2026-12-26"}); code != 201 {
		t.Fatalf("content %d", code)
	}
	if code, _ := call(t, h, "POST", "/api/ads", tokA, map[string]any{
		"campaign": "زراعة", "spend_egp": 1000, "impressions": 10000, "clicks": 300,
		"leads": 20, "revenue_egp": 5000}); code != 201 {
		t.Fatalf("ads %d", code)
	}
	code, summary := call(t, h, "GET", "/api/ads/summary", tokA, nil)
	if code != 200 || summary["cpl_egp"].(float64) != 50 || summary["roas"].(float64) != 5 {
		t.Fatalf("ads summary: %d %v", code, summary)
	}
	if code, _ := call(t, h, "POST", "/api/subscription", tokA, map[string]string{"plan": "growth"}); code != 200 {
		t.Fatalf("subscription %d", code)
	}
	if code, demo := call(t, h, "POST", "/api/magic/demo", "", map[string]string{
		"prompt": "مطعم برجر في التجمع"}); code != 200 || demo["readiness_score"] == nil {
		t.Fatalf("demo: %d %v", code, demo)
	}
}
func itoa(v int64) string { return strconv.FormatInt(v, 10) }
