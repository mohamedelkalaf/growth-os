"use client";
import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import { Shell, Card } from "@/components/Shell";

export default function Ads() {
  const [s, setS] = useState<any>(null);
  const [form, setForm] = useState({ campaign: "", spend_egp: 1000, impressions: 10000, clicks: 300, leads: 20, revenue_egp: 5000 });
  async function load() { setS(await api("/api/ads/summary").catch(() => null)); }
  useEffect(() => { load(); }, []);
  async function add() {
    await api("/api/ads", { method: "POST", body: JSON.stringify(form) });
    load();
  }
  const num = (k: string) => (e: React.ChangeEvent<HTMLInputElement>) =>
    setForm({ ...form, [k]: Number(e.target.value) });
  return (
    <Shell title="تحليل الإعلانات">
      <div className="grid">
        <Card title="تكلفة العميل"><p className="score">{s?.cpl_egp ?? "—"} ج</p></Card>
        <Card title="نسبة النقر"><p className="score">{s?.ctr_pct ?? "—"}٪</p></Card>
        <Card title="العائد ROAS"><p className="score">{s?.roas ?? "—"}×</p></Card>
      </div>
      <Card title="الحكم بلغة بسيطة"><p>{s?.verdict ?? "سجّل دخولك وأضف حملة."}</p></Card>
      <Card title="أضف حملة">
        <input placeholder="اسم الحملة" value={form.campaign} onChange={(e) => setForm({ ...form, campaign: e.target.value })} />
        <label>الإنفاق بالجنيه<input type="number" value={form.spend_egp} onChange={num("spend_egp")} /></label>
        <label>العملاء المحتملون<input type="number" value={form.leads} onChange={num("leads")} /></label>
        <label>الإيراد بالجنيه<input type="number" value={form.revenue_egp} onChange={num("revenue_egp")} /></label>
        <button onClick={add}>احسب واحفظ</button>
      </Card>
    </Shell>
  );
}
