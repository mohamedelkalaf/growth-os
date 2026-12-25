export const API_URL =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
  const token =
    typeof window !== "undefined" ? localStorage.getItem("growth_os_token") : null;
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
