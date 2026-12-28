"use client";
import { useEffect, useState } from "react";
import { Shell, Card } from "../../components/Shell";
import { v1, fmt, Overview } from "../../lib/growth";

export default function BusinessCore() {
  const [form, setForm] = useState({ name: "", sector: "", city: "", branches: "", products: "", goals: "" });
  const [ov, setOv] = useState<Overview | null>(null);
  const [msg, setMsg] = useState("");
  useEffect(() => { v1<Overview>("/api/v1/overview").then(setOv).catch(() => {}); }, []);
  async function save() {
    try {
      await v1("/api/v1/business", { method: "POST", body: JSON.stringify({ name: form.name, sector: form.sector, city: form.city,
        branches: form.branches.split(",").map((s) => s.trim()).filter(Boolean),
        products: form.products.split(",").map((s) => s.trim()).filter(Boolean),
        goals: form.goals.split(",").map((s) => s.trim()).filter(Boolean) }) });
      localStorage.setItem("growth_os_business", form.name);
      setMsg("اتحفظ قلب النشاط. كل الوحدات هتقرأ من نفس البيانات.");
    } catch (e: any) { setMsg(e.message); }
  }
  const set = (k: string) => (e: any) => setForm({ ...form, [k]: e.target.value });
  return (
    <Shell title="قلب النشاط — Business Core" subtitle="Business Digital Twin: نشاط وفروع ومنتجات وعملاء ومعاملات ومنافسون في مكان واحد">
      <Card title="بيانات النشاط">
        <div className="form-grid">
          <label>اسم النشاط<input value={form.name} onChange={set("name")} placeholder="نور ماركتس" /></label>
          <label>القطاع<input value={form.sector} onChange={set("sector")} placeholder="ريتيل" /></label>
          <label>المدينة<input value={form.city} onChange={set("city")} placeholder="القاهرة والجيزة" /></label>
          <label>الفروع (بفاصلة)<input value={form.branches} onChange={set("branches")} placeholder="مدينة نصر, التجمع, الشيخ زايد" /></label>
          <label>المنتجات/الخدمات<input value={form.products} onChange={set("products")} /></label>
          <label>الأهداف<input value={form.goals} onChange={set("goals")} placeholder="رفع الربح, تقليل الهدر" /></label>
        </div>
        <button onClick={save}>حفظ</button> <span className="muted">{msg}</span>
      </Card>
      {ov && <Card title="التوأم الرقمي الحالي">
        <p className="muted">معاملات مستوردة: {fmt(ov.transactions)} · عملاء: {fmt(ov.customers)} · فروع في البيانات: {Object.keys(ov.branches).join("، ") || "لا يوجد بعد"}</p>
        <p>النشاط ← الفروع ← المنتجات ← العملاء ← المعاملات ← المنافسون ← الرؤى ← الفرص ← الخطط ← النتائج ← التعلم</p>
      </Card>}
    </Shell>
  );
}
