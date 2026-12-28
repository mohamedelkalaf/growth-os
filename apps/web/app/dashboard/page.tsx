"use client";
import { useEffect, useState } from "react";
import Link from "next/link";
import { Shell, Card, EmptyData } from "../../components/Shell";
import { v1, fmt, Overview, Opportunity } from "../../lib/growth";

export default function Dashboard() {
  const [ov, setOv] = useState<Overview | null>(null);
  const [opps, setOpps] = useState<Opportunity[]>([]);
  const [err, setErr] = useState("");
  useEffect(() => {
    v1<Overview>("/api/v1/overview").then(setOv).catch((e) => setErr(e.message));
    v1<Opportunity[]>("/api/v1/radar").then(setOpps).catch(() => {});
  }, []);
  const trend = ov ? Object.entries(ov.trend).sort() : [];
  const max = Math.max(1, ...trend.map(([, v]) => v));
  const points = trend.map(([d, v], i) => `${(i / Math.max(1, trend.length - 1)) * 560 + 20},${170 - (v / max) * 140}`).join(" ");
  return (
    <Shell title="لوحة القيادة التنفيذية" subtitle="إيراد وربح وتسويق وفروع وفرص — من بياناتك المستوردة فقط">
      {err && <Card title="محتاج تسجيل دخول"><p className="muted">{err}</p><Link className="btn" href="/login">سجل دخولك</Link></Card>}
      {ov && ov.transactions === 0 && <EmptyData />}
      {ov && ov.transactions > 0 && <>
        <p className="muted"><b className="accent">{ov.business?.name}</b> · {ov.data_source} · {fmt(ov.transactions)} معاملة · {fmt(ov.customers)} عميل · {ov.cycle.join(" → ")}</p>
        <div className="kpi-row">
          {ov.kpis.map((k) => (
            <div className="kpi" key={k.key}><span>{k.label}</span><b>{fmt(k.value)} <small>{k.unit}</small></b>
              <span className="src">{k.formula}<br />المصدر: {k.source} · ثقة {Math.round(k.confidence * 100)}٪{k.verified ? " · مؤكد" : " · تقديري"}</span>
              <details><summary>مكونات الرقم</summary>{Object.entries(k.components).map(([n, v]) => <div key={n}>{n}: {fmt(v)}</div>)}</details>
            </div>
          ))}
        </div>
        <div className="viz"><h2>اتجاه الإيرادات</h2>
          <svg viewBox="0 0 600 190" className="chart"><polyline points={points} fill="none" stroke="#16C784" strokeWidth="3" /></svg>
          <p className="muted">{trend.map(([d, v]) => `${d}: ${fmt(v)} ج`).join(" · ")}</p></div>
        <Card title="مقارنة الفروع"><table><thead><tr><th>الفرع</th><th>الإيراد</th><th>الربح الإجمالي</th><th>الطلبات</th></tr></thead>
          <tbody>{Object.entries(ov.branches).map(([b, v]) => <tr key={b}><td>{b || "بدون فرع"}</td><td>{fmt(v.revenue)} ج</td><td>{fmt(v.profit)} ج</td><td>{fmt(v.orders)}</td></tr>)}</tbody></table></Card>
        <Card title="أهم الفرص والقرار التالي">
          {opps.length === 0 ? <p className="muted">لا فرص مكتشفة من البيانات الحالية.</p> : opps.slice(0, 3).map((o) => (
            <p key={o.id}><b className="accent">{o.title}</b> — أثر متوقع {fmt(o.estimated_impact_egp)} ج · ثقة {Math.round(o.confidence * 100)}٪ · {o.recommended_action}</p>))}
          <Link className="btn" href="/radar">افتح رادار الفرص</Link>
        </Card>
      </>}
    </Shell>
  );
}
