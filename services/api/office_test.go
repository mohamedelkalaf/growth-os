package main

import "testing"

func TestOfficeCommandDistributionAndIsolation(t *testing.T) {
	h := (&server{newStore()}).routes()
	tokA := registerLogin(t, h, "office-a@example.com")
	tokB := registerLogin(t, h, "office-b@example.com")

	// Save a decision first so office work is tied to brand decisions.
	if code, _ := call(t, h, "POST", "/api/decision", tokA, realisticClinic()); code != 201 {
		t.Fatalf("save decision %d", code)
	}
	code, office := call(t, h, "GET", "/api/office", tokA, nil)
	if code != 200 {
		t.Fatalf("office %d", code)
	}
	agents := office["agents"].([]any)
	if len(agents) != 4 { // starter plan limit
		t.Fatalf("starter should have 4 agents, got %d", len(agents))
	}
	usage := office["usage"].(map[string]any)
	if usage["commands_limit"].(float64) != 20 {
		t.Fatalf("starter command limit wrong: %v", usage)
	}

	code, out := call(t, h, "POST", "/api/office/command", tokA,
		map[string]string{"command": "عاوز حملة إعلانات تجيب حجوزات الأسبوع ده"})
	if code != 201 {
		t.Fatalf("command %d %v", code, out)
	}
	tasks := out["tasks"].([]any)
	if len(tasks) < 3 {
		t.Fatalf("ads command should distribute to ads+analytics+finance, got %d", len(tasks))
	}
	first := tasks[0].(map[string]any)
	if first["status"] != "pending_approval" {
		t.Fatalf("task must need approval: %v", first)
	}
	taskID := int64(first["id"].(float64))
	if code, _ := call(t, h, "POST", "/api/office/tasks/"+itoa(taskID)+"/approve", tokB, nil); code != 404 {
		t.Fatalf("cross-tenant task approve should be 404, got %d", code)
	}
	if code, out := call(t, h, "POST", "/api/office/tasks/"+itoa(taskID)+"/approve", tokA, nil); code != 200 || out["status"] != "approved" {
		t.Fatalf("approve own task: %d %v", code, out)
	}

	// Demo office works without account and ties to brand decision.
	code, demo := call(t, h, "POST", "/api/office/demo", "", map[string]any{
		"command": "رجعولي العملاء القدام على واتساب", "brand": realisticClinic()})
	if code != 200 || len(demo["tasks"].([]any)) < 2 {
		t.Fatalf("demo office: %d %v", code, demo)
	}
	if code, _ := call(t, h, "POST", "/api/office/command", tokA, map[string]string{"command": ""}); code != 400 {
		t.Fatalf("empty command should be 400, got %d", code)
	}
}

func TestPlanLimits(t *testing.T) {
	if a, c := planLimits("starter"); a != 4 || c != 20 {
		t.Fatalf("starter limits %d %d", a, c)
	}
	if a, c := planLimits("growth"); a != 8 || c != 100 {
		t.Fatalf("growth limits %d %d", a, c)
	}
	if a, c := planLimits("pro"); a != 8 || c != 500 {
		t.Fatalf("pro limits %d %d", a, c)
	}
}
