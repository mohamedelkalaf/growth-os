package main

import (
	"net/http"
	"testing"
)

func realisticClinic() BrandInput {
	return BrandInput{
		BrandName: "كابيتال دينتال", Sector: "عيادات أسنان", Area: "مدينة نصر والتجمع والشيخ زايد",
		MainOffer: "زراعة الأسنان", PriceEGP: 12000, MarginPct: 45,
		MonthlyBudgetEGP: 60000, Rating: 4.5, ReviewsCount: 1200,
		MessagesMonth: 900, BookingsMonth: 180, SalesMonth: 54, RevenueMonthEGP: 648000,
		NoShowPct: 22, ReplyMinutes: 95, DormantCustomers: 4500,
		Channels: []ChannelInput{
			{Name: "فيسبوك", SpendEGP: 40000, Messages: 600, Bookings: 120, Sales: 40, RevenueEGP: 480000},
			{Name: "جوجل", SpendEGP: 20000, Messages: 300, Bookings: 60, Sales: 14, RevenueEGP: 168000},
		},
		Competitors: []CompetitorInput{
			{Name: "منافس أ", Price: 14000, Rating: 4.4, Area: "مدينة نصر"},
			{Name: "منافس ب", Price: 13500, Rating: 4.3, Area: "التجمع"},
		},
		Complaints: []ComplaintInput{
			{Topic: "انتظار طويل يوم الكشف", Count: 18},
			{Topic: "السعر", Count: 6},
		},
	}
}

func TestDecisionEngineRealisticClinic(t *testing.T) {
	rep := buildDecisionReport(realisticClinic())
	if rep.Top == nil || len(rep.Decisions) < 4 {
		t.Fatalf("expected ranked decisions, got %d", len(rep.Decisions))
	}
	// Margin per sale = 12000*45% = 5400. Dormant reactivation mid = 4500*2.5%*5400 - cost.
	// Decisions must be sorted by impact desc.
	for i := 1; i < len(rep.Decisions); i++ {
		if rep.Decisions[i].ImpactScore > rep.Decisions[i-1].ImpactScore {
			t.Fatalf("decisions not ranked by financial impact")
		}
	}
	for _, d := range rep.Decisions {
		if d.Do == "" || d.Dont == "" || len(d.Evidence) == 0 || len(d.Assumptions) == 0 || len(d.Tasks) == 0 {
			t.Fatalf("decision %s missing do/dont/evidence/assumptions/tasks", d.ID)
		}
		if d.ExpectedProfit.Low > d.ExpectedProfit.Mid || d.ExpectedProfit.Mid > d.ExpectedProfit.High {
			t.Fatalf("decision %s range not ordered: %+v", d.ID, d.ExpectedProfit)
		}
	}
	if rep.Metrics["margin_per_sale_egp"].(float64) != 5400 {
		t.Fatalf("margin calc wrong: %v", rep.Metrics["margin_per_sale_egp"])
	}
	if rep.Metrics["msg_to_booking_pct"].(float64) != 20 {
		t.Fatalf("funnel calc wrong: %v", rep.Metrics["msg_to_booking_pct"])
	}
	// Google channel: 14 sales*5400=75600 profit vs 20000 spend => profitable,
	// so no stop-waste; pricing-up should appear (12000 < 13750*0.9, rating higher).
	types := map[string]bool{}
	for _, d := range rep.Decisions {
		types[d.ID] = true
	}
	for _, want := range []string{"reactivate", "funnel-leak", "no-show", "pricing-up", "complaint-fix"} {
		if !types[want] {
			t.Fatalf("missing decision %s in %v", want, types)
		}
	}
	if types["stop-waste"] {
		t.Fatalf("no channel is losing money here; stop-waste must not fire")
	}
}

func TestDecisionStopWasteFiresOnLosingChannel(t *testing.T) {
	in := realisticClinic()
	in.Channels = append(in.Channels, ChannelInput{
		Name: "تيك توك", SpendEGP: 30000, Messages: 500, Bookings: 20, Sales: 2, RevenueEGP: 24000})
	rep := buildDecisionReport(in)
	found := false
	for _, d := range rep.Decisions {
		if d.ID == "stop-waste" {
			found = true
			// Loss = 30000 - 2*5400 = 19200.
			if d.ExpectedProfit.Mid != 19200 {
				t.Fatalf("stop-waste saving wrong: %v", d.ExpectedProfit)
			}
		}
	}
	if !found {
		t.Fatalf("stop-waste should fire for losing channel")
	}
}

func TestDecisionEndpointsAndIsolation(t *testing.T) {
	h := (&server{newStore()}).routes()
	body := realisticClinic()
	code, out := call(t, h, "POST", "/api/decision/demo", "", body)
	if code != 200 || out["top_decision"] == nil {
		t.Fatalf("demo decision: %d %v", code, out)
	}
	tokA := registerLogin(t, h, "dec-a@example.com")
	tokB := registerLogin(t, h, "dec-b@example.com")
	code, saved := call(t, h, "POST", "/api/decision", tokA, body)
	if code != 201 || saved["status"] != "pending_approval" {
		t.Fatalf("save decision: %d %v", code, saved)
	}
	id := int64(saved["id"].(float64))
	if code, _ := call(t, h, "POST", "/api/decision/"+itoa(id)+"/approve", tokB, nil); code != http.StatusNotFound {
		t.Fatalf("cross-tenant approve should be 404, got %d", code)
	}
	if code, out := call(t, h, "POST", "/api/decision/"+itoa(id)+"/approve", tokA, nil); code != 200 || out["status"] != "approved" {
		t.Fatalf("approve own decision: %d %v", code, out)
	}
	if code, _ := call(t, h, "POST", "/api/decision/demo", "", BrandInput{}); code != 400 {
		t.Fatalf("empty brand should be 400, got %d", code)
	}
}
