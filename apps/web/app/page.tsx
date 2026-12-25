"use client";
import Link from "next/link";
import { useState } from "react";
import { api, plans, type MagicKit } from "@/lib/api";

const examples = [
  "عيادة أسنان في مدينة نصر بنعمل زراعة وفينير",
  "مطعم برجر في التجمع بنوصل بسرعة",
  "محل ملابس في الإسكندرية عندنا توصيل",
  "صالون حلاقة في المنصورة بنحجز بالواتساب",
];

export default function Landing() {
  const [prompt, setPrompt] = useState(examples[0]);
  const [kit, setKit] = useState<MagicKit | null>(null);
  const [error, setError] = useState("");
  async function demo() {
    setError("");
    try {
      setKit(await api<MagicKit>("/api/magic/demo", {
        method: "POST", body: JSON.stringify({ prompt }),
      }));
    } catch {
      setError("الـAPI مش شغال دلوقتي. شغّل خدمة Go على المنفذ 8080 وجرّب تاني.");
    }
  }
  return (
    <>
      <section className="hero">
        <strong>Growth OS</strong>
        <h1>قرار واحد واضح لبراندك، <span className="accent">بالأرقام والأدلة</span></h1>
        <p className="muted">دخّل أرقامك الحقيقية: أسعارك وهامشك وقنواتك ومنافسينك وشكاوى عملائك، وهنقولك اعمل إيه وما تعملش إيه وليه، والتكلفة والعائد المتوقع كمدى بافتراضاته — قرار يتشاف بعينك قبل ما يتقرأ.</p>
        <div className="card">
          <h2>جرّب نظام النمو على نشاطك</h2>
          <div className="grid">
            {examples.map((e) => <button key={e} onClick={() => setPrompt(e)}>{e}</button>)}
          </div>
          <textarea value={prompt} onChange={(e) => setPrompt(e.target.value)} rows={3} />
          <button onClick={demo}>ابنِ نظام النمو</button>{" "}
          <Link className="btn" href="/decision">طلّع قرار براندي</Link>{" "}<Link className="btn" href="/login">ابدأ حسابك</Link>
          {error && <p>{error}</p>}
          {kit && (
            <div>
              <p className="score">{kit.readiness_score}</p>
              <h3>{kit.landing.headline}</h3>
              <p className="muted">{kit.landing.subheadline}</p>
              <p>{kit.landing.offer_box}</p>
              <h3>ردود واتساب جاهزة للاعتماد</h3>
              {kit.whatsapp_templates.map((t) => <p key={t.intent}><b>{t.intent}:</b> {t.text}</p>)}
              <h3>محتوى ٧ أيام</h3>
              {kit.content_calendar_7d.map((d) => <p key={d.day}><b>{d.day} — {d.angle}:</b> {d.caption}</p>)}
              <p className="muted">{kit.approval}. {kit.ad_plan.rule}.</p>
            </div>
          )}
        </div>
      </section>
      <section className="hero">
        <h2>منهجية نجاح، مش وعود</h2>
        <div className="grid">
          {["قرار واضح بالأدلة من أرقامك", "مكتب افتراضي وفريق Agents تديهم أوامر", "قياس صريح: تكلفة العميل والعائد", "اعتماد بشري قبل أي صرف أو إرسال"].map((x) => (
            <div className="card" key={x}>{x}</div>
          ))}
        </div>
        <h2>الباقات</h2>
        <div className="grid">
          {plans.map((p) => (
            <div className="card" key={p.id}>
              <h3>{p.name}</h3><p className="score">{p.price} ج</p>
              <p className="muted">شهريًا — {p.credits} رصيد ذكاء، {p.seats} مقاعد</p>
            </div>
          ))}
        </div>
      </section>
    </>
  );
}
