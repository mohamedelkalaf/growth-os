"use client";
import { useEffect, useState } from "react";
import { Shell, Card } from "../../components/Shell";
import { v1, fmt, Plan } from "../../lib/growth";

export default function Planner() {
  const [plans, setPlans] = useState<Plan[]>([]);
  const [actual, setActual] = useState<Record<number, string>>({});
  const [msg, setMsg] = useState("");
  const load = () => v1<Plan[]>("/api/v1/plans").then(setPlans).catch((e) => setMsg(e.message));
  useEffect(() => { load(); }, []);
  async function act(id: number, action: string) {
    try {
      const body = action === "measure" ? JSON.stringify({ actual_revenue_egp: Number(actual[id] || 0), actual_cost_egp: 0 }) : undefined;
      const out: any = await v1(`/api/v1/plans/${id}/${action}`, { method: "POST", body });
      if (action === "measure") setMsg(`قبل ${fmt(out.before_revenue_egp)} ج ← بعد ${fmt(out.after_revenue_egp)} ج · فرق ${fmt(out.delta_egp)} ج · صافي ${fmt(out.net_egp)} ج`);
      load();
    } catch (e: any) { setMsg(e.message); }
  }
  return (
    <Shell title="مخطط النمو — Growth Planner" subtitle="فرصة ← خطة بمهام ومسؤول وميزانية ← اعتماد بشري ← قياس قبل/بعد">
      {msg && <Card title="النتيجة"><p>{msg}</p></Card>}
      {plans.length === 0 && <Card title="لا خطط بعد"><p className="muted">حوّل فرصة من الرادار لخطة تنفيذ.</p></Card>}
      {plans.map((p) => (
        <section className="decision-card" key={p.id}>
          <div className="decision-head"><span className="rank">{p.status}</span><span className="chip">مسؤول: {p.owner}</span><span className="chip ghost">ميزانية {fmt(p.budget_egp)} ج</span></div>
          <h2>{p.title}</h2><p className="muted">{p.objective}</p>
          <p>خط الأساس {fmt(p.baseline_revenue_egp)} ج · أثر متوقع {fmt(p.expected_impact_egp)} ج{p.approved_by ? ` · اعتمدها ${p.approved_by}` : ""}</p>
          <div className="tasks">{p.tasks.map((t) => <div className="task" key={t.title}><b>{t.title}</b><span>{t.owner} · خلال {t.due_days} يوم · {t.status}</span><em>القياس: {t.measure}</em></div>)}</div>
          {p.status === "pending_approval" && <p><button onClick={() => act(p.id, "approve")}>اعتماد بشري للخطة والميزانية</button></p>}
          {p.status === "approved" && <p><input placeholder="الإيراد الفعلي بعد التنفيذ (ج)" value={actual[p.id] || ""} onChange={(e) => setActual({ ...actual, [p.id]: e.target.value })} />
            <button onClick={() => act(p.id, "measure")}>تسجيل القياس قبل/بعد</button></p>}
          {p.status === "completed" && <p className="accent">اكتمل القياس: بعد {fmt(p.actual_revenue_egp || 0)} ج مقابل أساس {fmt(p.baseline_revenue_egp)} ج</p>}
        </section>
      ))}
    </Shell>
  );
}
