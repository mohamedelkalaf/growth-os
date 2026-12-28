"use client";
import { useState } from "react";
import { Shell, Card } from "../../components/Shell";
import { v1, templates } from "../../lib/growth";

const kinds = [["transactions", "المعاملات والمبيعات"], ["customers", "العملاء"], ["competitors", "المنافسون"], ["market", "إشارات السوق"]] as const;

export default function ImportPage() {
  const [kind, setKind] = useState<string>("transactions");
  const [csv, setCsv] = useState("");
  const [msg, setMsg] = useState("");
  async function submit() {
    try {
      const out: any = await v1(`/api/v1/import/${kind}`, { method: "POST", body: JSON.stringify({ csv }) });
      setMsg(`تم استيراد ${out.imported} سجل.` + (out.errors?.length ? " أخطاء: " + out.errors.join("؛ ") : ""));
    } catch (e: any) { setMsg(e.message); }
  }
  function download() {
    const a = document.createElement("a");
    a.href = URL.createObjectURL(new Blob([templates[kind]], { type: "text/csv" }));
    a.download = `growth-os-${kind}-template.csv`; a.click();
  }
  return (
    <Shell title="استيراد البيانات الحقيقية" subtitle="Excel يتحفظ CSV ثم يستورد هنا — بياناتك أنت، معزولة في حسابك">
      <Card title="اختر نوع البيانات">
        <select value={kind} onChange={(e) => setKind(e.target.value)}>
          {kinds.map(([k, label]) => <option key={k} value={k}>{label}</option>)}
        </select>
        <p><button className="ghost-btn" onClick={download}>نزّل قالب CSV</button></p>
        <input type="file" accept=".csv,text/csv" onChange={async (e) => { const f = e.target.files?.[0]; if (f) setCsv(await f.text()); }} />
        <textarea rows={10} value={csv} onChange={(e) => setCsv(e.target.value)} placeholder="أو الصق محتوى CSV هنا" />
        <button onClick={submit}>استيراد وحساب المؤشرات</button>
        <p className="muted">{msg}</p>
      </Card>
    </Shell>
  );
}
