import { API_URL } from "./api";

export async function v1<T>(path: string, init: RequestInit = {}): Promise<T> {
  const token = typeof window !== "undefined" ? localStorage.getItem("growth_os_token") : null;
  const res = await fetch(`${API_URL}${path}`, {
    ...init,
    headers: { "Content-Type": "application/json", ...(token ? { Authorization: `Bearer ${token}` } : {}), ...(init.headers ?? {}) },
  });
  if (!res.ok) {
    const e = await res.json().catch(() => ({}));
    throw new Error(e.error || `API ${res.status}`);
  }
  return res.json() as Promise<T>;
}
export type KPI = { key: string; label: string; value: number; unit: string; formula: string; source: string; verified: boolean; confidence: number; components: Record<string, number> };
export type Overview = { business: any; kpis: KPI[]; branches: Record<string, Record<string, number>>; trend: Record<string, number>; transactions: number; customers: number; data_source: string; cycle: string[] };
export type Opportunity = { id: string; title: string; problem: string; evidence: string[]; sources: string[]; confidence: number; estimated_impact_egp: number; effort: string; priority: number; recommended_action: string; timeframe_days: number; status: string; baseline_revenue_egp: number; suggested_budget_egp: number };
export type Plan = { id: number; title: string; objective: string; owner: string; budget_egp: number; status: string; tasks: { title: string; owner: string; due_days: number; measure: string; status: string }[]; baseline_revenue_egp: number; expected_impact_egp: number; actual_revenue_egp?: number; actual_cost_egp?: number; approved_by?: string };
export const fmt = (n: number) => new Intl.NumberFormat("ar-EG", { maximumFractionDigits: 0 }).format(n || 0);
export const templates: Record<string, string> = {
  transactions: "date,branch,product,channel,customer_id,revenue,cogs,orders,marketing_spend,leads,qualified_leads\n2026-12-01,مدينة نصر,منتج أ,facebook,c1,100000,60000,500,10000,1000,800\n",
  customers: "id,name,branch,segment,last_purchase,orders,revenue\nc1,عميل,مدينة نصر,vip,2026-12-01,5,50000\n",
  competitors: "name,price,rating,reviews,offer,source,date\nمنافس أ,1200,4.5,300,خصم 10%,موقع المنافس,2026-12-28\n",
  market: "title,finding,evidence,source,date,confidence,impact,action\nطلب متزايد,بحث المنطقة ارتفع,حجم بحث شهري موثق,مصدر بحث رسمي,2026-12-28,0.8,عالي,اختبار عرض محلي\n",
};
