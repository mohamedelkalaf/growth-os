# Growth OS — أول إصدار حقيقي (v1)

رؤية كاملة لمنصة متكاملة، تنفيذ مرحلي. هذا الإصدار قابل للاستخدام والبيع على بيانات العميل الحقيقية، وليس نسخة تجريبية ولا عرضًا شكليًا.

## الشغال فعليًا
- حسابات وصلاحيات: owner / admin / analyst / viewer، عزل كامل لكل tenant، إضافة فريق من المالك.
- استيراد Excel/CSV: معاملات، عملاء، منافسون، إشارات سوق — بقوالب جاهزة وتقارير أخطاء صفية.
- خمس وحدات مترابطة حول Business Digital Twin واحد:
  Business Core، Market Intelligence، Competitor Intelligence، Growth Opportunity Radar، Growth Planner.
- كل KPI محسوب من البيانات المستوردة بمصدر وحساب ومكونات drill-down:
  Revenue, Gross Profit/Margin, Marketing Spend, ROAS, ROI على الربح, AOV, CAC, Conversion.
- رادار فرص من البيانات: عملاء نائمون، فرع ضعيف، قناة خاسرة (ROAS<1.5)، فجوة منافسين —
  كل فرصة بدليل ومصدر وثقة وأثر مالي وافتراضات مكتوبة.
- الفرصة تتحول لخطة: مهام ومسؤول وميزانية، اعتماد بشري (owner/admin) قبل التنفيذ،
  وقياس قبل/بعد بصافي الأثر. لا صرف/نشر/إرسال بدون موافقة بشرية.
- واجهة عربي RTL بهوية Figma: Graphite #0B0F14، Surface #111821، Emerald #16C784،
  Blue #36A3FF، Sidebar يمين 264px، Top Nav 84px.
- حفظ دائم على القرص (DATA_FILE JSON) + مخطط PostgreSQL مع RLS في
  `infra/migrations/002_growth_os_v1.sql` للنشر الإنتاجي.

## تشغيل
```bash
cd services/api && DATA_FILE=./growth-os-data.json PORT=8080 go run .
cd apps/web && NEXT_PUBLIC_API_URL=http://localhost:8080 npm run build && npm run start
```

## مراحل تالية — ليست شغالة الآن
AI Workforce بموافقات، تكاملات Meta/Google/WhatsApp Business Platform الرسمية،
بوابة دفع مصرية، دومين واستضافة إنتاجية، خدمات تنفيذ Marketplace، وحدات
Revenue/Customer/Geo/CRM/Campaign/Creative/Agency بعمق كامل. البنية مصممة لها
(multi-tenant: Organization → Workspaces → Businesses → Branches) دون تمثيلها كشغالة.

## اختبار الدفع
قطاع واحد أولًا، 20 نشاطًا مؤهلًا، النجاح ودائع/اشتراكات مدفوعة وتجديد.
