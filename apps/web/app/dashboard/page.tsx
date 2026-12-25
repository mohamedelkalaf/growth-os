"use client";
import Link from "next/link";
import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import { Shell, Card } from "@/components/Shell";

export default function Dashboard() {
  const [me, setMe] = useState<any>(null);
  const [ads, setAds] = useState<any>(null);
  useEffect(() => {
    api("/api/me").then(setMe).catch(() => setMe({ error: "سجّل دخولك الأول" }));
    api("/api/ads/summary").then(setAds).catch(() => null);
  }, []);
  return (
    <Shell title="لوحة التحكم">
      <div className="grid">
        <Card title="نشاطك"><p>{me?.profile?.name ?? me?.error ?? "جاري التحميل…"}</p><p className="muted">الباقة: {me?.tenant?.plan ?? "—"}</p></Card>
        <Card title="الإعلانات"><p>الإنفاق: {ads?.spend_egp ?? 0} ج — العملاء: {ads?.leads ?? 0}</p><p className="muted">{ads?.verdict ?? ""}</p></Card>
        <Card title="الخطوة الجاية"><p className="muted">اعتمد الردود، انشر المحتوى، وقيس الحجوزات مش اللايكات.</p><Link className="btn" href="/onboarding">الإعداد السريع</Link></Card>
      </div>
    </Shell>
  );
}
