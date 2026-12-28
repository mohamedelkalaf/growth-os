"use client";
import { useEffect, useState } from "react";
import { Shell, Card } from "../../components/Shell";
import { generatePlan, ABO_FATMA, type MarketingInput, type MarketingPlan } from "../../lib/marketing-plan";

const CHANNELS = ["فيسبوك", "إنستجرام", "تيك توك", "واتساب", "خرائط جوجل", "لافتات ومطبوعات"];
const empty: MarketingInput = { name: "", activity: "", place: "", goal: "زباين جدد ومبيعات أكتر", budget: 3000, channels: ["فيسبوك", "واتساب"] };

export default function Marketing() {
  const [form, setForm] = useState<MarketingInput>(empty);
  const [plan, setPlan] = useState<MarketingPlan | null>(null);
  const [approved, setApproved] = useState(false);
  useEffect(() => {
    const saved = localStorage.getItem("growth_os_marketing_input");
    if (saved) { const i = JSON.parse(saved); setForm(i); setPlan(generatePlan(i)); }
    else { setForm(ABO_FATMA); setPlan(generatePlan(ABO_FATMA)); }
  }, []);
  const set = (k: keyof MarketingInput, v: string | number | string[]) => setForm({ ...form, [k]: v });
  const build = (input: MarketingInput) => {
    localStorage.setItem("growth_os_marketing_input", JSON.stringify(input));
    localStorage.setItem("growth_os_business", input.name);
    setPlan(generatePlan(input)); setApproved(false);
  };
  return (
    <Shell title="اعمل ماركتينج لمشروعي" subtitle="دخّل بيانات مشروعك، والمنصة تطلع لك خطة ماركتينج جاهزة للتنفيذ مرقمة — وانت تعتمد قبل أي نشر أو صرف">
      <Card title="١) مشروعك">
        <div className="form-grid">
          <label>اسم المشروع<input value={form.name} onChange={(e) => set("name", e.target.value)} placeholder="مثال: ABO FATMA للحلاقة" /></label>
          <label>النشاط<input value={form.activity} onChange={(e) => set("activity", e.target.value)} placeholder="محل حلاقة / مطعم / عيادة…" /></label>
          <label>المكان<input value={form.place} onChange={(e) => set("place", e.target.value)} placeholder="القرية أو الحي، المدينة، المحافظة" /></label>
          <label>هدفك<input value={form.goal} onChange={(e) => set("goal", e.target.value)} /></label>
          <label>ميزانية الماركتينج الشهرية (جنيه)<input type="number" min={0} value={form.budget} onChange={(e) => set("budget", Number(e.target.value))} /></label>
        </div>
        <p className="muted">قنواتك الحالية:</p>
        <div className="quick-orders">
          {CHANNELS.map((c) => (
            <button key={c} type="button" className={form.channels.includes(c) ? "" : "ghost-btn"}
              onClick={() => set("channels", form.channels.includes(c) ? form.channels.filter((x) => x !== c) : [...form.channels, c])}>{c}</button>
          ))}
        </div>
        <p>
          <button onClick={() => build(form)} disabled={!form.name || !form.activity || !form.place}>اعمل خطة الماركتينج</button>{" "}
          <button className="ghost-btn" onClick={() => { setForm(ABO_FATMA); build(ABO_FATMA); }}>مثال جاهز: ABO FATMA للحلاقة — صفط العنب</button>
        </p>
      </Card>

      {plan && (
        <>
          <section className="decision-card top">
            <div className="decision-head"><span className="rank">خطة ٣٠ يوم جاهزة للتنفيذ</span><span className="chip ghost">موافقتك قبل النشر والصرف</span></div>
            <h2>{plan.headline}</h2>
            <p><b>الجمهور:</b> {plan.audience}</p>
            <p><b>الرسالة:</b> {plan.message}</p>
            <p><b>العرض:</b> {plan.offer}</p>
          </section>

          <Card title="٢) خطوات التنفيذ مرقمة">
            {plan.steps.map((s, idx) => (
              <div className="task" key={s.title} style={{ marginBottom: 12 }}>
                <b>{idx + 1}. {s.title}</b><span>{s.detail}</span>
                <em>المسؤول: {s.owner} · التوقيت: {s.when}</em>
              </div>
            ))}
          </Card>

          <div className="grid">
            <Card title="المحتوى والفيديوهات"><ul>{plan.content.map((c) => <li key={c}>{c}</li>)}</ul></Card>
            <Card title="الإعلانات"><p className="muted">{plan.ads}</p></Card>
            <Card title="واتساب والحجز"><p className="muted">{plan.whatsapp}</p></Card>
            <Card title="اللافتات والمطبوعات"><p className="muted">{plan.signage}</p></Card>
          </div>

          <Card title="٣) الميزانية المقترحة">
            <table><tbody>
              {plan.budgetSplit.map(([k, v]) => <tr key={k}><td>{k}</td><td><b>{v.toLocaleString("ar-EG")} جنيه</b></td></tr>)}
            </tbody></table>
            <p className="muted">تقسيم مقترح من ميزانيتك، يتعدل بموافقتك. مفيش صرف إعلاني من غير اعتمادك للإعلان والميزانية.</p>
          </Card>

          <Card title="٤) قياس النتيجة">
            <ul>{plan.measure.map((m) => <li key={m}>{m}</li>)}</ul>
            {!approved
              ? <button onClick={() => setApproved(true)}>اعتمد الخطة وابدأ التنفيذ</button>
              : <p className="accent"><b>الخطة معتمدة ✅</b> الخطوة الجاية: نجهز أول أصل — صفحة المحل والفيديو الكبير ورسائل واتساب — ونراجعها معاك قبل النشر.</p>}
          </Card>
        </>
      )}
    </Shell>
  );
}
