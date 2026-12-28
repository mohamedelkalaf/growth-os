"use client";
import { useEffect, useState } from "react";
import Link from "next/link";
import { Shell, Card } from "../../components/Shell";
import { v1, fmt } from "../../lib/growth";

export default function Competitors() {
  const [rows, setRows] = useState<any[]>([]);
  useEffect(() => { v1<any[]>("/api/v1/competitors").then(setRows).catch(() => {}); }, []);
  const avg = rows.length ? rows.reduce((a, r) => a + r.price_egp, 0) / rows.length : 0;
  return (
    <Shell title="ذكاء المنافسين — Competitor Intelligence" subtitle="أسعار وعروض وتقييمات بمصدر وتاريخ لكل سجل">
      {rows.length === 0 && <Card title="لا منافسين بعد"><p className="muted">استورد بيانات منافسين موثقة المصدر.</p><Link className="btn" href="/import">استيراد المنافسين</Link></Card>}
      {rows.length > 0 && <Card title={`مصفوفة المنافسة — متوسط السعر ${fmt(avg)} ج`}>
        <table><thead><tr><th>المنافس</th><th>السعر</th><th>التقييم</th><th>المراجعات</th><th>العرض</th><th>المصدر والتاريخ</th></tr></thead>
        <tbody>{rows.map((r) => <tr key={r.id}><td>{r.name}</td><td>{fmt(r.price_egp)} ج</td><td>{r.rating}</td><td>{fmt(r.reviews)}</td><td>{r.offer}</td><td className="muted">{r.source} · {r.date}</td></tr>)}</tbody></table>
      </Card>}
    </Shell>
  );
}
