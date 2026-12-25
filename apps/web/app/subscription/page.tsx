"use client";
import { useState } from "react";
import { api, plans, officePlans } from "@/lib/api";
import { Shell, Card } from "@/components/Shell";

export default function Subscription() {
  const [msg, setMsg] = useState("");
  async function choose(plan: string) {
    try {
      await api("/api/subscription", { method: "POST", body: JSON.stringify({ plan }) });
      setMsg("اتسجلت الباقة. الدفع الفعلي يحتاج بوابة دفع مصرية معتمدة.");
    } catch { setMsg("سجّل دخولك كصاحب نشاط الأول."); }
  }
  return (
    <Shell title="الاشتراك">
      <div className="grid">
        {plans.map((p) => (
          <Card key={p.id} title={p.name}>
            <p className="score">{p.price} ج</p>
            <p className="muted">شهريًا — {p.credits} رصيد ذكاء، {p.seats} مقاعد</p>
            <p>🏢 مكتب افتراضي وفريق Agents: {officePlans.find((o) => o.id === p.id)?.agents} Agents · {officePlans.find((o) => o.id === p.id)?.commands} أمر شهريًا، بأوامر وقرارات واعتمادات خاصة ببراندك</p>
            <button onClick={() => choose(p.id)}>اختر الباقة</button>
          </Card>
        ))}
      </div>
      {msg && <p>{msg}</p>}
    </Shell>
  );
}
