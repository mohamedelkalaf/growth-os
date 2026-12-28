"use client";
import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { Shell, Card, EmptyData } from "../../components/Shell";
import { v1, fmt, Opportunity } from "../../lib/growth";

export default function Radar() {
  const [opps, setOpps] = useState<Opportunity[]>([]);
  const [msg, setMsg] = useState("");
  const router = useRouter();
  useEffect(() => { v1<Opportunity[]>("/api/v1/radar").then(setOpps).catch((e) => setMsg(e.message)); }, []);
  async function toPlan(o: Opportunity) {
    try {
      await v1("/api/v1/plans", { method: "POST", body: JSON.stringify({ opportunity_id: o.id }) });
      router.push("/planner");
    } catch (e: any) { setMsg(e.message); }
  }
  return (
    <Shell title="رادار الفرص — Growth Opportunity Radar" subtitle="فرص مكتشفة من بياناتك، مرتبة بالأولوية والأثر المالي والثقة">
      {msg && <p className="danger">{msg}</p>}
      {opps.length === 0 && <EmptyData />}
      {opps.length > 0 && <div className="radar-wrap">
        <div className="radar-disc">{opps.map((o, i) => <span key={o.id} className="radar-dot" title={o.title}
          style={{ insetInlineStart: `${18 + i * 20}%`, top: `${22 + (i % 3) * 24}%` }} />)}</div>
        <div>{opps.map((o) => (
          <section className="decision-card" key={o.id}>
            <div className="decision-head"><span className="rank">أولوية {o.priority}</span><span className="chip">ثقة {Math.round(o.confidence * 100)}٪</span><span className="chip ghost">جهد {o.effort} · {o.timeframe_days} يوم</span></div>
            <h2>{o.title}</h2><p>{o.problem}</p>
            <p><b className="accent">الأثر المالي المتوقع: {fmt(o.estimated_impact_egp)} ج</b> · ميزانية مقترحة {fmt(o.suggested_budget_egp)} ج · خط أساس الإيراد {fmt(o.baseline_revenue_egp)} ج</p>
            <ul>{o.evidence.map((e) => <li key={e}>{e}</li>)}</ul>
            <p className="muted">المصادر: {o.sources.join("، ")}</p>
            <p><b>الإجراء:</b> {o.recommended_action}</p>
            <button onClick={() => toPlan(o)}>حوّلها لخطة تنفيذ</button>
          </section>))}
        </div>
      </div>}
    </Shell>
  );
}
