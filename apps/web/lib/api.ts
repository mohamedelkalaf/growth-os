export const API_URL =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
  const token =
    typeof window !== "undefined" ? localStorage.getItem("growth_os_token") : null;
  try {
    const res = await fetch(`${API_URL}${path}`, {
      ...init,
      headers: {
        "Content-Type": "application/json",
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...(init.headers ?? {}),
      },
    });
    if (!res.ok) throw new Error(`API ${res.status}`);
    return (await res.json()) as T;
  } catch (err) {
    // Public frontend-only deployment (GitHub Pages): demo endpoints fall
    // back to labelled example data so the product can be seen working.
    // Account/saved-data endpoints still require the live API.
    const demo = await import("./demo");
    if (path === "/api/decision/demo") return demo.demoDecisionReport as T;
    if (path === "/api/office/demo") return demo.demoOffice as T;
    if (path === "/api/magic/demo") return demo.demoMagicKit as T;
    throw err;
  }
}

export type MagicKit = {
  readiness_score: number;
  profile: { name: string; sector: string; city: string; offer: string; audience: string };
  landing: { headline: string; subheadline: string; cta: string; offer_box: string };
  whatsapp_templates: { intent: string; text: string }[];
  content_calendar_7d: { day: string; angle: string; caption: string }[];
  ad_plan: { objective: string; budget_test_egp_per_day: number; measure: string; rule: string };
  approval: string;
};

export const plans = [
  { id: "starter", name: "البداية", price: 499, credits: 200, seats: 2 },
  { id: "growth", name: "النمو", price: 1499, credits: 1000, seats: 5 },
  { id: "pro", name: "الاحترافي", price: 3999, credits: 5000, seats: 15 },
];

export type DecisionRange = { low: number; mid: number; high: number };
export type Decision = {
  id: string; type: string; title: string; do: string; dont: string; why: string;
  evidence: string[]; cost_egp: number; expected_profit_egp: DecisionRange;
  expected_sales: DecisionRange; assumptions: string[]; risk: string;
  confidence: string; impact_score: number;
  tasks: { title: string; owner: string; due_days: number; measure: string }[];
};
export type DecisionReport = {
  brand: string; headline: string; top_decision: Decision | null;
  decisions: Decision[]; metrics: Record<string, number>;
  visuals: {
    funnel: { stage: string; value: number }[];
    channels: { name: string; spend_egp: number; cpl_egp: number; profit_egp: number; messages: number; sales: number; losing: boolean }[];
    competitors: { name: string; price_egp: number; rating: number; you: boolean }[];
    money_curve: { month: number; now_egp: number; with_decision_egp: number }[];
  };
  disclaimer: string;
};

export type OfficeAgent = {
  id: string; name: string; role: string; department: string; emoji: string;
  status: string; current_task: string; desk: number;
};
export type OfficeTask = {
  id: number; agent_id: string; agent_name: string; title: string;
  result: string; status: string; due_days: number;
};
export const officePlans = [
  { id: "starter", agents: 4, commands: 20 },
  { id: "growth", agents: 8, commands: 100 },
  { id: "pro", agents: 8, commands: 500 },
];
