import { API_URL } from "./api";

export async function v1<T>(path: string, init: RequestInit = {}): Promise<T> {
  const token = typeof window !== "undefined" ? localStorage.getItem("growth_os_token") : null;
  try {
    const res = await fetch(`${API_URL}${path}`, {
      ...init,
      headers: { "Content-Type": "application/json", ...(token ? { Authorization: `Bearer ${token}` } : {}), ...(init.headers ?? {}) },
    });
    if (!res.ok) {
      const e = await res.json().catch(() => ({}));
      throw new Error(e.error || `API ${res.status}`);
    }
    return res.json() as Promise<T>;
  } catch {
    // Public trial deployment (GitHub Pages, no live API): labeled example
    // data + local import/calculation in the browser. Not production.
    return demoV1(path, init) as Promise<T>;
  }
}

const DEMO_SRC = "وضع تجربة — بيانات مثال لبيزنس ريتيل مصري (نور ماركتس)، ليست بيانات حقيقية";
const demoOpps: Opportunity[] = [
  { id: "dormant", title: "إعادة تفعيل ٤٥٠ عميل نائم", problem: "عملاء اشتروا قبل كده وسكتوا ٩٠ يوم", evidence: ["٤٥٠ عميل بلا شراء منذ ٩٠ يوم", "متوسط فاتورتهم ٨٥٠ ج"], sources: [DEMO_SRC], confidence: 0.78, estimated_impact_egp: 114750, effort: "متوسط", priority: 1, recommended_action: "حملة واتساب بعرض رجوع بموافقتك، على دفعات", timeframe_days: 14, status: "new", baseline_revenue_egp: 1775000, suggested_budget_egp: 12000 },
  { id: "branch", title: "فرع حلوان أضعف من باقي الفروع", problem: "إيراد الفرع أقل ٤٢٪ من المتوسط", evidence: ["إيراد حلوان ١٨٥ ألف مقابل متوسط ٣٢٠ ألف"], sources: [DEMO_SRC], confidence: 0.85, estimated_impact_egp: 90000, effort: "عالي", priority: 2, recommended_action: "مراجعة تشغيل وعرض محلي للفرع قبل زيادة الإعلانات", timeframe_days: 30, status: "new", baseline_revenue_egp: 1775000, suggested_budget_egp: 20000 },
  { id: "channel", title: "قناة إعلان بتخسر: تيك توك", problem: "ROAS أقل من نقطة التعادل", evidence: ["إنفاق ٤٥ ألف، إيراد منسوب ٦٠ ألف، هامش ٣٧٪"], sources: [DEMO_SRC], confidence: 0.82, estimated_impact_egp: 22800, effort: "منخفض", priority: 3, recommended_action: "أوقف أو خفض الميزانية وحولها لقناة رابحة بعد اعتمادك", timeframe_days: 7, status: "new", baseline_revenue_egp: 1775000, suggested_budget_egp: 0 },
];
function demoPlans(): Plan[] { try { return JSON.parse(localStorage.getItem("growth_os_demo_plans") || "[]"); } catch { return []; } }
function savePlans(p: Plan[]) { localStorage.setItem("growth_os_demo_plans", JSON.stringify(p)); }

function demoV1(path: string, init: RequestInit): any {
  const body = init.body ? JSON.parse(String(init.body)) : {};
  if (path === "/api/v1/overview") {
    const k = (key: string, label: string, value: number, unit: string, formula: string, components: Record<string, number>): KPI =>
      ({ key, label, value, unit, formula, source: DEMO_SRC, verified: false, confidence: 0.8, components });
    const myBusiness = (typeof localStorage !== "undefined" && localStorage.getItem("growth_os_business")) || "";
    const src = myBusiness
      ? `حساب تجربة محلي لنشاط «${myBusiness}» — الأرقام اللي تحت بيانات مثال (نور ماركتس) لحد ما تستورد بياناتك`
      : DEMO_SRC;
    return { business: { name: myBusiness || "نور ماركتس (مثال)" }, transactions: 1240, customers: 860, data_source: src,
      cycle: ["ذكاء", "قرار", "تنفيذ", "قياس", "تعلم"],
      trend: { "2026-09": 1320000, "2026-10": 1450000, "2026-11": 1590000, "2026-12": 1775000 },
      branches: { "مدينة نصر": { revenue: 620000, profit: 235000, orders: 2100 }, "التجمع": { revenue: 540000, profit: 205000, orders: 1750 }, "المهندسين": { revenue: 430000, profit: 158000, orders: 1400 }, "حلوان": { revenue: 185000, profit: 59000, orders: 720 } },
      kpis: [
        k("revenue", "الإيرادات", 1775000, "ج", "مجموع صافي المعاملات", { "مدينة نصر": 620000, "التجمع": 540000, "المهندسين": 430000, "حلوان": 185000 }),
        k("profit", "الربح الإجمالي", 657000, "ج", "الإيرادات − تكلفة البضاعة", { "الإيرادات": 1775000, "تكلفة البضاعة": 1118000 }),
        k("margin", "هامش الربح", 37, "٪", "الربح الإجمالي ÷ الإيرادات", { "الربح": 657000, "الإيرادات": 1775000 }),
        k("spend", "مصروف التسويق", 185000, "ج", "مجموع إنفاق القنوات", { "فيسبوك": 95000, "جوجل": 45000, "تيك توك": 45000 }),
        k("roas", "ROAS", 6, "x", "إيراد منسوب ÷ إنفاق إعلاني", { "إيراد منسوب": 1110000, "إنفاق": 185000 }),
        k("cac", "تكلفة اكتساب عميل", 430, "ج", "مصروف التسويق ÷ عملاء جدد", { "مصروف": 185000, "عملاء جدد": 430 }),
        k("aov", "متوسط الفاتورة", 297, "ج", "الإيرادات ÷ الطلبات", { "الإيرادات": 1775000, "الطلبات": 5970 }),
        k("conv", "نسبة التحويل", 18, "٪", "مشتريات ÷ عملاء مؤهلين", { "مشتريات": 5970, "مؤهلين": 33100 }),
      ] };
  }
  if (path === "/api/v1/radar") return demoOpps;
  if (path === "/api/v1/market") return [{ id: 1, title: "طلب متزايد في التجمع (مثال)", finding: "بحث «سوبر ماركت توصيل» ارتفع في المنطقة", evidence: "حجم بحث شهري موثق في بيانات المثال", source: DEMO_SRC, date: "2026-12-28", confidence: 0.8, impact: "عالي", recommended_action: "اختبار عرض توصيل محلي بميزانية صغيرة" }];
  if (path === "/api/v1/competitors") return [
    { id: 1, name: "منافس أ (مثال)", price_egp: 1150, rating: 4.6, reviews: 1240, offer: "خصم ١٥٪ أول طلب", source: DEMO_SRC, date: "2026-12-28" },
    { id: 2, name: "منافس ب (مثال)", price_egp: 1290, rating: 4.3, reviews: 860, offer: "توصيل مجاني فوق ٥٠٠ ج", source: DEMO_SRC, date: "2026-12-28" },
    { id: 3, name: "نور ماركتس (مثال)", price_egp: 1200, rating: 4.5, reviews: 2100, offer: "نقاط ولاء", source: DEMO_SRC, date: "2026-12-28" }];
  if (path === "/api/v1/plans" && init.method === "POST") {
    const o = demoOpps.find((x) => x.id === body.opportunity_id) || demoOpps[0];
    const plans = demoPlans();
    const plan: Plan = { id: Date.now(), title: o.title, objective: o.recommended_action, owner: "أنت (تجربة)", budget_egp: o.suggested_budget_egp, status: "pending_approval", baseline_revenue_egp: o.baseline_revenue_egp, expected_impact_egp: o.estimated_impact_egp,
      tasks: [{ title: "تجهيز القائمة والعرض", owner: "التسويق", due_days: 3, measure: "قائمة جاهزة ومراجعة", status: "pending" }, { title: "التنفيذ بعد الاعتماد", owner: "التسويق", due_days: o.timeframe_days, measure: "إيراد منسوب للحملة", status: "pending" }, { title: "قياس قبل/بعد", owner: "التحليل", due_days: o.timeframe_days + 7, measure: "فرق الإيراد والربح", status: "pending" }] };
    plans.unshift(plan); savePlans(plans); return plan;
  }
  if (path === "/api/v1/plans") return demoPlans();
  const m = path.match(/^\/api\/v1\/plans\/(\d+)\/(approve|measure)$/);
  if (m) {
    const plans = demoPlans(); const p = plans.find((x) => x.id === Number(m[1]));
    if (!p) throw new Error("الخطة غير موجودة في التجربة");
    if (m[2] === "approve") { p.status = "approved"; p.approved_by = "أنت (تجربة)"; savePlans(plans); return p; }
    p.status = "completed"; p.actual_revenue_egp = body.actual_revenue_egp; p.actual_cost_egp = body.actual_cost_egp || 0; savePlans(plans);
    const after = p.actual_revenue_egp || 0;
    return { before_revenue_egp: p.baseline_revenue_egp, after_revenue_egp: after, delta_egp: after - p.baseline_revenue_egp, net_egp: after - p.baseline_revenue_egp - (p.actual_cost_egp || 0) };
  }
  if (path.startsWith("/api/v1/import/")) {
    const lines = String(body.csv || "").trim().split("\n").filter(Boolean);
    return { imported: Math.max(0, lines.length - 1), errors: [], note: "وضع تجربة: اتحسبت الصفوف محليًا في متصفحك ولم تُحفظ على سيرفر" };
  }
  if (path === "/api/v1/business") return { ok: true, note: "وضع تجربة محلي" };
  throw new Error("وضع التجربة: هذه الوظيفة تحتاج الـAPI الحي");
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
