# Growth OS

مساعد نموّ وتسويق ذكي للمشاريع الصغيرة في مصر: صندوق وارد موحد، رد ذكي بموافقة بشرية، محتوى وجدولة، وتحليل إعلانات مبسط — بالعامية المصرية. ده المنتج اللي هيشتغل للسوق.

## المعمارية — أقوى تركيبة عملية
- **الموقع: Next.js + TypeScript** (`apps/web`) — عربي RTL: هبوط، دخول، لوحة تحكم، إعداد سريع، وارد، محتوى، إعلانات، اشتراك.
- **الـAPI والرسائل والأتمتة: Go** (`services/api`) — دخول وصلاحيات، عزل بيانات كل عميل، وارد موحد، رد ذكي باعتماد بشري، محتوى وجدولة، تحليل إعلانات، اشتراكات، سجل تدقيق.
- **Python للذكاء الاصطناعي فقط** (`services/ai`) — خدمة منفصلة ورا الـAPI، مش الموقع.
- **PostgreSQL + Redis** في `docker-compose.yml`، ومخطط قاعدة الإنتاج في `infra/migrations/`.

## التشغيل محليًا (من غير أسرار)
```bash
cd services/api && go run .                 # API على :8080 (ذاكرة محلية للتجربة)
cd apps/web && npm install && npm run dev   # الموقع على :3000
python3 services/ai/app.py                  # خدمة AI على :8090 (اختياري)
```

## الاختبار
```bash
cd services/api && go test ./...
cd apps/web && npm run typecheck && npm run build
```

## النشر
`docker compose up -d --build` بعد ضبط `.env` من `.env.example`. التفاصيل وما يلزم قبل الإطلاق العام (دومين، استضافة، مراجعات Meta/WhatsApp، بوابة دفع، مفاتيح AI) في `docs/deployment.md`.

## منهجية النجاح
مشكلة مؤلمة، نتيجة ملموسة، قياس صريح، احتفاظ، إيراد، وقصة أرقام صادقة من غير أرقام مختلقة: `docs/growth-methodology.md`.

## الوثائق
- `docs/system-architecture.md` — المعمارية ومراحل التكاملات الرسمية
- `docs/database-blueprint.md` — مخطط قاعدة البيانات وقواعد العزل
- `docs/ux-ui-blueprint.md` — الشاشات والهوية
- `docs/deployment.md` — التشغيل والنشر
- `docs/growth-methodology.md` — منهجية النجاح

لا اتصال حي ولا أسرار في المستودع؛ الإرسال والنشر والصرف الإعلاني تتطلب دائمًا موافقة صاحب النشاط وربطًا رسميًا معتمدًا. مجلدا `backend/` و`frontend/` نسخة MVP الأولى (legacy) والمنتج الحالي في `apps/` و`services/`.
