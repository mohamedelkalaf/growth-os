"use client";
import { useMemo, useState } from "react";
import { api, type Decision, type DecisionReport } from "@/lib/api";
import { Shell } from "@/components/Shell";

const fmt = (n: number) => Math.round(n).toLocaleString("ar-EG");

const preset = {
  brand_name: "كابيتال دينتال", sector: "عيادات أسنان", area: "مدينة نصر والتجمع والشيخ زايد",
  main_offer: "زراعة الأسنان", price_egp: 12000, margin_pct: 45, monthly_budget_egp: 60000,
  rating: 4.5, reviews_count: 1200, messages_month: 900, bookings_month: 180,
  sales_month: 54, revenue_month_egp: 648000, no_show_pct: 22, reply_minutes: 95,
  dormant_customers: 4500,
  channels: [
    { name: "فيسبوك", spend_egp: 40000, messages: 600, bookings: 120, sales: 40, revenue_egp: 480000 },
    { name: "جوجل", spend_egp: 20000, messages: 300, bookings: 60, sales: 14, revenue_egp: 168000 },
    { name: "تيك توك", spend_egp: 30000, messages: 500, bookings: 20, sales: 2, revenue_egp: 24000 },
  ],
  competitors: [
    { name: "منافس أ", price_egp: 14000, rating: 4.4, area: "مدينة نصر" },
    { name: "منافس ب", price_egp: 13500, rating: 4.3, area: "التجمع" },
    { name: "منافس ج", price_egp: 15500, rating: 4.7, area: "الشيخ زايد" },
  ],
  complaints: [
    { topic: "انتظار طويل يوم الكشف", count: 18 },
    { topic: "السعر", count: 6 },
    { topic: "صعوبة الحجز", count: 4 },
  ],
};

function Funnel({ data }: { data: DecisionReport["visuals"]["funnel"] }) {
  const max = Math.max(...data.map((d) => d.value), 1);
  return (
    <div className="viz">
      <h3>قمع فلوسك: رسالة ← حجز ← بيع</h3>
      {data.map((d, i) => (
        <div key={d.stage} className="funnel-row">
          <span>{d.stage}</span>
          <div className="bar-track">
            <div className="bar-fill grow" style={{ width: `${(d.value / max) * 100}%`, opacity: 1 - i * 0.22 }} />
          </div>
          <b>{fmt(d.value)}</b>
          {i > 0 && <em>{data[i - 1].value ? Math.round((d.value / data[i - 1].value) * 100) : 0}٪ تحويل</em>}
        </div>
      ))}
    </div>
  );
}

function MoneyCurve({ data }: { data: DecisionReport["visuals"]["money_curve"] }) {
  const W = 560, H = 220, P = 34;
  const vals = data.flatMap((d) => [d.now_egp, d.with_decision_egp]);
  const min = Math.min(0, ...vals), max = Math.max(...vals, 1);
  const x = (i: number) => P + (i * (W - 2 * P)) / Math.max(data.length - 1, 1);
  const y = (v: number) => H - P - ((v - min) / (max - min || 1)) * (H - 2 * P);
  const line = (key: "now_egp" | "with_decision_egp") =>
    data.map((d, i) => `${x(i)},${y(d[key])}`).join(" ");
  const last = data[data.length - 1];
  return (
    <div className="viz">
      <h3>منحنى الفلوس ٦ شهور: دلوقتي مقابل بعد القرار الأول</h3>
      <svg viewBox={`0 0 ${W} ${H}`} className="chart" role="img" aria-label="منحنى الربح التراكمي">
        <line x1={P} y1={y(0)} x2={W - P} y2={y(0)} stroke="#1d3a52" />
        <polyline points={line("now_egp")} fill="none" stroke="#f59e0b" strokeWidth="3" className="draw" />
        <polyline points={line("with_decision_egp")} fill="none" stroke="#10b981" strokeWidth="4" className="draw" />
        {data.map((d, i) => (
          <g key={d.month}>
            <circle cx={x(i)} cy={y(d.with_decision_egp)} r="4" fill="#10b981" />
            <text x={x(i)} y={H - 8} fill="#a9bfc9" fontSize="12" textAnchor="middle">شهر {d.month}</text>
          </g>
        ))}
      </svg>
      <p><span className="dot green" /> بعد القرار: <b>{fmt(last.with_decision_egp)} ج</b>{" "}
        <span className="dot amber" /> من غيره: <b>{fmt(last.now_egp)} ج</b>{" "}
        <span className="accent">الفرق {fmt(last.with_decision_egp - last.now_egp)} ج</span></p>
      <p className="muted">سيناريو الحالة المتوسطة للقرار الأول، بافتراضاته المكتوبة تحت — مش وعد.</p>
    </div>
  );
}

function CompetitorMap({ data }: { data: DecisionReport["visuals"]["competitors"] }) {
  const W = 560, H = 260, P = 44;
  const prices = data.map((d) => d.price_egp);
  const minP = Math.min(...prices) * 0.92, maxP = Math.max(...prices) * 1.05;
  const x = (p: number) => P + ((p - minP) / (maxP - minP || 1)) * (W - 2 * P);
  const y = (r: number) => H - P - ((r - 3.6) / 1.4) * (H - 2 * P);
  return (
    <div className="viz">
      <h3>رادار المنافسين: السعر × التقييم — انت فين منهم؟</h3>
      <svg viewBox={`0 0 ${W} ${H}`} className="chart" role="img" aria-label="خريطة المنافسين">
        {[4, 4.5, 5].map((r) => (
          <g key={r}>
            <line x1={P} y1={y(r)} x2={W - P} y2={y(r)} stroke="#1d3a52" strokeDasharray="4 5" />
            <text x={8} y={y(r) + 4} fill="#a9bfc9" fontSize="12">{r}★</text>
          </g>
        ))}
        {data.map((d) => (
          <g key={d.name} className="pulse-dot">
            <circle cx={x(d.price_egp)} cy={y(d.rating)} r={d.you ? 13 : 9}
              fill={d.you ? "#10b981" : "#3b82f6"} opacity={d.you ? 1 : 0.75} />
            <text x={x(d.price_egp)} y={y(d.rating) - 18} fill={d.you ? "#10b981" : "#cfe3ee"}
              fontSize="13" fontWeight={d.you ? 900 : 400} textAnchor="middle">
              {d.name} · {fmt(d.price_egp)}ج
            </text>
          </g>
        ))}
        <text x={W - P} y={H - 10} fill="#a9bfc9" fontSize="12" textAnchor="end">السعر ←</text>
      </svg>
    </div>
  );
}

function ChannelBars({ data }: { data: DecisionReport["visuals"]["channels"] }) {
  const max = Math.max(...data.map((d) => Math.abs(d.profit_egp)), 1);
  return (
    <div className="viz">
      <h3>قنواتك: مين بيكسبك ومين بيخسرك؟</h3>
      {data.map((c) => (
        <div key={c.name} className="funnel-row">
          <span>{c.name}</span>
          <div className="bar-track">
            <div className={`bar-fill grow ${c.losing ? "red" : ""}`}
              style={{ width: `${(Math.abs(c.profit_egp) / max) * 100}%` }} />
          </div>
          <b className={c.losing ? "danger" : "accent"}>{c.profit_egp >= 0 ? "+" : ""}{fmt(c.profit_egp)} ج</b>
          <em>رسالة بـ{fmt(c.cpl_egp)}ج · {fmt(c.sales)} بيع</em>
        </div>
      ))}
    </div>
  );
}

function DecisionCard({ d, rank }: { d: Decision; rank: number }) {
  const maxAbs = Math.max(Math.abs(d.expected_profit_egp.high), 1);
  return (
    <article className={`decision-card ${rank === 0 ? "top" : ""}`}>
      <div className="decision-head">
        <span className="rank">{rank === 0 ? "القرار الأول — اعمله دلوقتي" : `قرار ${rank + 1}`}</span>
        <span className="chip">{d.type}</span>
        <span className="chip ghost">ثقة: {d.confidence}</span>
      </div>
      <h2>{d.title}</h2>
      <div className="do-dont">
        <div className="do"><h4>اعمل كده</h4><p>{d.do}</p></div>
        <div className="dont"><h4>ما تعملش كده</h4><p>{d.dont}</p></div>
      </div>
      <div className="range-viz" aria-label="مدى العائد المتوقع">
        <div className="range-track">
          <div className="range-fill grow" style={{
            insetInlineStart: `${Math.max(0, (d.expected_profit_egp.low / maxAbs) * 100)}%`,
            width: `${Math.max(4, ((d.expected_profit_egp.high - Math.max(0, d.expected_profit_egp.low)) / maxAbs) * 100)}%`,
          }} />
          <div className="range-mid" style={{ insetInlineStart: `${(d.expected_profit_egp.mid / maxAbs) * 100}%` }} />
        </div>
        <p>ربح متوقع شهريًا: <b className="accent">{fmt(d.expected_profit_egp.low)} ← {fmt(d.expected_profit_egp.mid)} ← {fmt(d.expected_profit_egp.high)} ج</b>
          {" "}· تكلفة التنفيذ {fmt(d.cost_egp)} ج · مبيعات إضافية متوقعة {fmt(d.expected_sales.low)}–{fmt(d.expected_sales.high)}</p>
      </div>
      <p><b>ليه؟</b> {d.why}</p>
      <ul>{d.evidence.map((e) => <li key={e}>{e}</li>)}</ul>
      <p className="muted"><b>الافتراضات:</b> {d.assumptions.join("؛ ")}</p>
      <p className="muted"><b>الخطر:</b> {d.risk}</p>
      <div className="tasks">
        {d.tasks.map((t) => (
          <div key={t.title} className="task">
            <b>{t.due_days === 0 ? "النهاردة" : `خلال ${t.due_days} يوم`}</b>
            <span>{t.title}</span><em>قياس: {t.measure}</em>
          </div>
        ))}
      </div>
    </article>
  );
}

export default function DecisionPage() {
  const [form, setForm] = useState({ ...preset });
  const [report, setReport] = useState<DecisionReport | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const set = (k: string, v: string) =>
    setForm((f) => ({ ...f, [k]: isNaN(Number(v)) || v === "" ? v : Number(v) }));
  const fields: [string, string][] = useMemo(() => [
    ["brand_name", "اسم البراند"], ["sector", "النشاط"], ["area", "المنطقة"],
    ["main_offer", "العرض الأساسي"], ["price_egp", "سعر العرض (ج)"], ["margin_pct", "هامش الربح ٪"],
    ["monthly_budget_egp", "ميزانية التسويق شهريًا (ج)"], ["rating", "تقييمك"],
    ["reviews_count", "عدد التقييمات"], ["messages_month", "رسائل الشهر"],
    ["bookings_month", "حجوزات الشهر"], ["sales_month", "مبيعات الشهر"],
    ["revenue_month_egp", "إيراد الشهر (ج)"], ["no_show_pct", "عدم حضور ٪"],
    ["reply_minutes", "متوسط زمن الرد (دقيقة)"], ["dormant_customers", "عملاء قدام نايمين"],
  ], []);

  async function run() {
    setLoading(true); setError("");
    try {
      setReport(await api<DecisionReport>("/api/decision/demo", {
        method: "POST", body: JSON.stringify(form),
      }));
    } catch {
      setError("الـAPI مش شغال دلوقتي. شغّل خدمة Go على المنفذ 8080 وجرّب تاني.");
    } finally { setLoading(false); }
  }

  return (
    <Shell title="قرار البراند">
      <p className="muted big">دخّل أرقامك الحقيقية، وهنطلع لك قرار واحد واضح الأول: اعمل إيه، ما تعملش إيه، ليه بالأدلة من بياناتك، هيكلف كام، والعائد المتوقع كمدى بافتراضاته. القرار يتشاف قبل ما يتقرأ.</p>
      <section className="card">
        <h2>بيانات براندك الحقيقية</h2>
        <div className="form-grid">
          {fields.map(([k, label]) => (
            <label key={k}>{label}
              <input value={String((form as any)[k])} onChange={(e) => set(k, e.target.value)} />
            </label>
          ))}
        </div>
        <p className="muted">القنوات والمنافسين والشكاوى محملة بمثال واقعي لعيادة — عدّل الأرقام الأساسية فوق وجرّب، وتحرير القنوات والمنافسين بالتفصيل في النسخة المحفوظة بحسابك.</p>
        <button onClick={run} disabled={loading}>{loading ? "بنحسب قرارك…" : "طلّع قراري"}</button>
        {error && <p className="danger">{error}</p>}
      </section>

      {report && (
        <>
          <section className="kpi-row">
            <div className="kpi"><span>هامش العملية</span><b>{fmt(report.metrics.margin_per_sale_egp)} ج</b></div>
            <div className="kpi"><span>رسالة ← حجز</span><b>{report.metrics.msg_to_booking_pct}٪</b></div>
            <div className="kpi"><span>أقصى تكلفة رسالة تكسبك</span><b>{fmt(report.metrics.max_cpl_egp)} ج</b></div>
            <div className="kpi"><span>ربحك الشهري الحالي</span><b className={report.metrics.current_monthly_profit_egp < 0 ? "danger" : "accent"}>{fmt(report.metrics.current_monthly_profit_egp)} ج</b></div>
          </section>
          {report.top_decision && <DecisionCard d={report.top_decision} rank={0} />}
          <div className="grid">
            <Funnel data={report.visuals.funnel} />
            <ChannelBars data={report.visuals.channels} />
          </div>
          <MoneyCurve data={report.visuals.money_curve} />
          <CompetitorMap data={report.visuals.competitors} />
          <h2>باقي القرارات مرتبة بالأثر المالي</h2>
          {report.decisions.slice(1).map((d, i) => <DecisionCard key={d.id} d={d} rank={i + 1} />)}
          <p className="muted">{report.disclaimer}</p>
        </>
      )}
    </Shell>
  );
}
