"use client";
import { useEffect, useState } from "react";
import Link from "next/link";
import { Shell, Card } from "../../components/Shell";
import { v1 } from "../../lib/growth";

export default function Market() {
  const [rows, setRows] = useState<any[]>([]);
  useEffect(() => { v1<any[]>("/api/v1/market").then(setRows).catch(() => {}); }, []);
  return (
    <Shell title="ذكاء السوق — Market Intelligence" subtitle="كل رؤية بدليل ومصدر وتاريخ وثقة وأثر وإجراء مقترح">
      {rows.length === 0 && <Card title="لا إشارات سوق بعد"><p className="muted">استورد إشارات سوق موثقة المصدر من ملف CSV. النظام لن يخترع اتجاهات سوق.</p><Link className="btn" href="/import">استيراد إشارات السوق</Link></Card>}
      {rows.map((r) => <Card key={r.id} title={r.title}>
        <p>{r.finding}</p><p className="muted">الدليل: {r.evidence}<br />المصدر: {r.source} · {r.date} · ثقة {Math.round((r.confidence || 0) * 100)}٪ · الأثر: {r.impact}</p>
        <p><b className="accent">الإجراء المقترح:</b> {r.recommended_action}</p></Card>)}
    </Shell>
  );
}
