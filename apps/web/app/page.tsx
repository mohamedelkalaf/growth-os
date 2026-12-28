import Link from "next/link";
import { Logo } from "../components/Shell";

const modules = [
  ["Business Core", "توأم رقمي لنشاطك: فروع ومنتجات وعملاء ومعاملات في مكان واحد"],
  ["Market Intelligence", "رؤى سوق بدليل ومصدر وتاريخ وثقة — لا افتراضات متنكرة كحقائق"],
  ["Competitor Intelligence", "أسعار وعروض وتقييمات المنافسين بمصدر لكل سجل"],
  ["Growth Opportunity Radar", "فرص مرتبة بالأثر المالي والثقة والجهد، من بياناتك أنت"],
  ["Growth Planner", "الفرصة تتحول لخطة بمهام ومسؤول وميزانية واعتماد بشري وقياس قبل/بعد"],
];
export default function Landing() {
  return (
    <section className="hero">
      <Logo />
      <h1>من ذكاء النشاط إلى <span className="accent">نمو يتشاف في الأرقام</span></h1>
      <p className="muted big">Growth OS منصة ذكاء وتنفيذ نمو متكاملة: تفهم سوقك وعملاءك ومنافسيك وإيرادك، وتحول الفهم لقرار بالأدلة والأثر المالي، ثم خطة تنفيذ وقياس نتيجة. Intelligence → Decision → Execution → Measurement → Learning.</p>
      <p><Link className="btn" href="/marketing">اعمل ماركتينج لمشروعي</Link>{" "}<Link className="btn ghost-btn" href="/login">ابدأ حساب نشاطك</Link>{" "}<Link className="btn ghost-btn" href="/dashboard">لوحة القيادة</Link></p>
      <p className="muted big">دخّل اسم مشروعك ونشاطه ومكانه وهدفك وميزانيتك، والمنصة تطلع لك خطة ماركتينج جاهزة للتنفيذ مرقمة: جمهور ورسالة وعرض ومحتوى وفيديوهات وإعلانات وواتساب ولافتات وجدول ٣٠ يوم وقياس نتيجة — بموافقتك قبل النشر أو الصرف. جرّب مثال ABO FATMA للحلاقة في صفط العنب جاهزًا داخل الصفحة.</p>
      <div className="grid">
        {modules.map(([t, d]) => <div className="card" key={t}><h2>{t}</h2><p className="muted">{d}</p></div>)}
      </div>
      <div className="card">
        <h2>الرؤية الكاملة، بتنفيذ مرحلي صادق</h2>
        <p className="muted">الإصدار الحالي: الخمس وحدات أعلاه شغالة على بياناتك المستوردة. المراحل التالية — AI Workforce بموافقات بشرية، تكاملات Meta/Google/WhatsApp الرسمية، وخدمات تنفيذ — مصممة في البنية لكنها ليست شغالة بعد، ولن تُعرض كأنها شغالة. لا صرف إعلاني ولا نشر ولا إرسال بدون موافقة بشرية.</p>
      </div>
    </section>
  );
}
