import Link from "next/link";

const nav = [
  ["/dashboard", "لوحة التحكم"],
  ["/onboarding", "الإعداد السريع"],
  ["/inbox", "صندوق الوارد"],
  ["/content", "المحتوى"],
  ["/ads", "الإعلانات"],
  ["/subscription", "الاشتراك"],
] as const;

export function Shell({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div className="shell">
      <aside>
        <Link href="/" className="logo">Growth OS</Link>
        <p>مساعد نموّ وتسويق ذكي للمشاريع الصغيرة في مصر</p>
        <nav>
          {nav.map(([href, label]) => (
            <Link key={href} href={href}>{label}</Link>
          ))}
          <Link href="/login">تسجيل الدخول</Link>
        </nav>
      </aside>
      <main>
        <h1>{title}</h1>
        {children}
      </main>
    </div>
  );
}

export function Card({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <section className="card">
      <h2>{title}</h2>
      {children}
    </section>
  );
}
