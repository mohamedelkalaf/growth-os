import Link from "next/link";

const nav = [
  ["/decision", "قرار البراند"],
  ["/office", "المكتب الافتراضي"],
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
        <p>منتج قرار للبراند: اعمل إيه، ما تعملش إيه، وليه بالأرقام</p>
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
