"use client";
import { useState } from "react";
import { api, type MagicKit } from "@/lib/api";
import { Shell, Card } from "@/components/Shell";

export default function Onboarding() {
  const [prompt, setPrompt] = useState("عيادة أسنان في مدينة نصر بنعمل زراعة وفينير");
  const [kit, setKit] = useState<MagicKit | null>(null);
  const [msg, setMsg] = useState("");
  async function build() {
    try {
      const out = await api<{ kit: MagicKit }>("/api/magic/onboard", {
        method: "POST", body: JSON.stringify({ prompt }),
      });
      setKit(out.kit); setMsg("اتحفظ كمسودة تستنى اعتمادك.");
    } catch { setMsg("سجّل دخولك الأول أو راجع تشغيل الـAPI."); }
  }
  async function approve() {
    try { await api("/api/magic/approve", { method: "POST", body: "{}" }); setMsg("تم الاعتماد. الربط الرسمي للقنوات هو الخطوة الجاية."); }
    catch { setMsg("مفيش مسودة مستنية اعتماد."); }
  }
  return (
    <Shell title="الإعداد السريع">
      <Card title="عرّفنا بنشاطك">
        <textarea rows={3} value={prompt} onChange={(e) => setPrompt(e.target.value)} />
        <button onClick={build}>ابنِ نظام النمو</button>{" "}
        <button onClick={approve}>اعتمد المسودة</button>
        {msg && <p>{msg}</p>}
        {kit && <><p className="score">{kit.readiness_score}</p><h3>{kit.landing.headline}</h3>
          {kit.whatsapp_templates.map((t) => <p key={t.intent}><b>{t.intent}:</b> {t.text}</p>)}</>}
      </Card>
    </Shell>
  );
}
