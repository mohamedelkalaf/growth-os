"use client";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useEffect, useState } from "react";

// Figma-matched shell: RTL sidebar on the right (264px), top navigation (84px),
// Graphite #0B0F14 / Surface #111821 / Emerald #16C784 / Blue #36A3FF.
const nav = [
  ["/marketing", "★", "اعمل ماركتينج لمشروعي"],
  ["/dashboard", "▦", "لوحة القيادة"],
  ["/business-core", "◈", "قلب النشاط Business Core"],
  ["/market", "◎", "ذكاء السوق"],
  ["/competitors", "⚔", "ذكاء المنافسين"],
  ["/radar", "⬢", "رادار الفرص"],
  ["/planner", "▣", "مخطط النمو"],
  ["/import", "⬆", "استيراد البيانات"],
  ["/login", "◆", "الحساب والفريق"],
] as const;

export function Logo() {
  return (
    <span className="logo-wrap">
      <span className="logo-mark" aria-hidden>
        <svg viewBox="0 0 32 32" width="26" height="26"><path d="M4 24 L13 14 L18 18 L28 6" fill="none" stroke="#0B0F14" strokeWidth="4" strokeLinecap="round" strokeLinejoin="round"/><path d="M20 6 H28 V14" fill="none" stroke="#0B0F14" strokeWidth="4" strokeLinecap="round" strokeLinejoin="round"/></svg>
      </span>
      <span><b className="logo-name">Growth OS</b><small className="logo-tag">من الذكاء إلى النمو المقاس</small></span>
    </span>
  );
}

export function Shell({ title, subtitle, children }: { title: string; subtitle?: string; children: React.ReactNode }) {
  const path = usePathname();
  const [business, setBusiness] = useState("نشاطك");
  useEffect(() => { setBusiness(localStorage.getItem("growth_os_business") || "نشاطك"); }, []);
  return (
    <div className="shell">
      <aside>
        <Link href="/"><Logo /></Link>
        <nav>
          {nav.map(([href, icon, label]) => (
            <Link key={href} href={href} className={path === href ? "active" : ""}><span className="nav-icon">{icon}</span>{label}</Link>
          ))}
        </nav>
        <div className="workspace-switcher">
          <b>{business}</b>
          <span>Workspace معزول · بياناتك فقط</span>
          <span className="pill">Intelligence → Decision → Execution → Measurement</span>
        </div>
      </aside>
      <div className="shell-main">
        <header className="topnav">
          <div className="topnav-title"><h1>{title}</h1>{subtitle && <p>{subtitle}</p>}</div>
          <div className="search">ابحث عن فرع، عميل، فرصة أو خطة…</div>
          <span className="pill">آخر ٣٠ يوم</span>
          <span className="icon-circle" title="الإشعارات والاعتمادات">🔔</span>
          <span className="avatar">م</span>
        </header>
        <main>{children}</main>
      </div>
    </div>
  );
}

export function Card({ title, children }: { title: string; children: React.ReactNode }) {
  return <section className="card"><h2>{title}</h2>{children}</section>;
}
export function EmptyData() {
  return (
    <section className="card empty-state">
      <h2>لسه مفيش بيانات حقيقية في حسابك</h2>
      <p className="muted">Growth OS مش هيعرض أرقام مثال. استورد معاملاتك وعملاءك ومنافسيك من Excel/CSV، وكل مؤشر هيتحسب من بياناتك بمصدر وحساب واضح.</p>
      <Link className="btn" href="/import">استورد بياناتك دلوقتي</Link>
    </section>
  );
}
