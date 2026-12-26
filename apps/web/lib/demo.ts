// Offline showcase data used only when the live Go API is unreachable
// (e.g. the public GitHub Pages deployment, which hosts the frontend only).
// Numbers mirror the preset brand in app/decision/page.tsx and are labelled
// as an example in the UI; saved/account data always comes from the API.
import type { DecisionReport, MagicKit, OfficeAgent, OfficeTask } from "./api";

export const demoMagicKit: MagicKit = {
  readiness_score: 82,
  profile: { name: "نشاطك", sector: "خدمات محلية", city: "مصر", offer: "عرضك الأساسي", audience: "عملاء منطقتك" },
  landing: {
    headline: "احجز مكانك النهاردة — رد سريع وحجز مؤكد",
    subheadline: "من غير انتظار ومن غير لف: ابعت رسالة وهنأكد حجزك في دقائق.",
    cta: "احجز على واتساب",
    offer_box: "كشف وتقييم أول مرة بسعر خاص لفترة محدودة",
  },
  whatsapp_templates: [
    { intent: "ترحيب", text: "أهلًا بيك 👋 تحب تحجز امتى؟ عندنا مواعيد النهاردة وبكرة." },
    { intent: "سعر", text: "السعر بيبدأ من كذا حسب الحالة، والكشف بيحدد بالظبط. تحب أحجز لك كشف؟" },
    { intent: "تأكيد", text: "تمام، حجزك اتأكد ✅ هنبعت لك تذكير قبل الميعاد." },
  ],
  content_calendar_7d: [
    { day: "السبت", angle: "مشكلة وحل", caption: "أكتر غلطة بتكلفك فلوس… وازاي تتجنبها" },
    { day: "الأحد", angle: "قبل/بعد", caption: "نتيجة حقيقية من شغلنا الأسبوع ده" },
    { day: "الاثنين", angle: "سؤال شائع", caption: "بيسألونا دايمًا: السعر كام؟ الإجابة بالتفصيل" },
    { day: "الثلاثاء", angle: "عرض", caption: "عرض الأسبوع لفترة محدودة" },
    { day: "الأربعاء", angle: "شهادة عميل", caption: "عميلنا بيحكي تجربته" },
    { day: "الخميس", angle: "كواليس", caption: "من جوه الشغل: ازاي بنجهز لكل عميل" },
    { day: "الجمعة", angle: "حجز", caption: "مواعيد الأسبوع الجاي فتحت — احجز مكانك" },
  ],
  ad_plan: { objective: "رسائل واتساب", budget_test_egp_per_day: 300, measure: "تكلفة الرسالة والحجز", rule: "اوقف أي إعلان تكلفة رسالته أعلى من حد الربح" },
  approval: "كل حاجة بتستنى اعتمادك قبل النشر أو الإرسال",
};

const decision = (d: any) => d;

export const demoDecisionReport: DecisionReport = {
  brand: "كابيتال دينتال",
  headline: "رجّع عملاءك القدام قبل ما تصرف جنيه إعلانات جديد",
  metrics: {
    margin_per_sale_egp: 5400, msg_to_booking_pct: 20, max_cpl_egp: 324,
    current_monthly_profit_egp: 201600,
  },
  top_decision: decision({
    id: "reactivate", type: "إعادة تنشيط", title: "رجّع ٤٥٠٠ عميل قديم على واتساب قبل أي إعلان جديد",
    do: "ابعت رسالة شخصية لعملاءك القدام بعرض كشف/متابعة، على دفعات يومية، وتابع الحجز والتأكيد.",
    dont: "ما تزودش ميزانية الإعلانات وانت قاعد على قاعدة عملاء نايمة أرخص بكتير.",
    why: "عندك ٤٥٠٠ عميل يعرفك، وتحويلك الحالي ٢٠٪ من الرسالة للحجز، وهامش العملية ٥٤٠٠ج.",
    evidence: ["٤٥٠٠ عميل قديم في قاعدتك", "هامش العملية ٥٤٠٠ج", "تحويل رسالة←حجز ٢٠٪", "تكلفة رسالة الإعلان الحالية ~٦٧ج"],
    cost_egp: 9000,
    expected_profit_egp: { low: 145300, mid: 435900, high: 726500 },
    expected_sales: { low: 27, mid: 81, high: 135 },
    assumptions: ["رد ٢–٦٪ من القاعدة", "تحويل حجز→بيع زي الحالي", "سقف طاقة تشغيلية ١٥٠٪ من مبيعاتك الشهرية"],
    risk: "لو الرد ضعيف، اوقف بعد أول دفعة وراجع نص الرسالة والعرض.",
    confidence: "متوسطة-عالية", impact_score: 95,
    tasks: [
      { title: "قسّم القاعدة واكتب رسالة لكل شريحة", owner: "مبيعات", due_days: 1, measure: "نسبة الرد" },
      { title: "ابعت أول دفعة ٣٠٠ رسالة باعتمادك", owner: "مبيعات", due_days: 2, measure: "حجوزات مؤكدة" },
      { title: "راجع النتيجة وقرر التوسع أو تعديل العرض", owner: "تحليل", due_days: 7, measure: "تكلفة الحجز والعائد" },
    ],
  }),
  decisions: [],
  visuals: {
    funnel: [
      { stage: "رسائل", value: 900 }, { stage: "حجوزات", value: 180 }, { stage: "مبيعات", value: 54 },
    ],
    channels: [
      { name: "فيسبوك", spend_egp: 40000, cpl_egp: 67, profit_egp: 176000, messages: 600, sales: 40, losing: false },
      { name: "جوجل", spend_egp: 20000, cpl_egp: 67, profit_egp: 55600, messages: 300, sales: 14, losing: false },
      { name: "تيك توك", spend_egp: 30000, cpl_egp: 60, profit_egp: -19200, messages: 500, sales: 2, losing: true },
    ],
    competitors: [
      { name: "انت", price_egp: 12000, rating: 4.5, you: true },
      { name: "منافس أ", price_egp: 14000, rating: 4.4, you: false },
      { name: "منافس ب", price_egp: 13500, rating: 4.3, you: false },
      { name: "منافس ج", price_egp: 15500, rating: 4.7, you: false },
    ],
    money_curve: [1, 2, 3, 4, 5, 6].map((m) => ({
      month: m, now_egp: 201600 * m, with_decision_egp: (201600 + 435900) * m,
    })),
  },
  disclaimer: "مثال محسوب من أرقام البراند المدخلة وافتراضات مكتوبة — مش وعد بنتيجة.",
};
demoDecisionReport.decisions = [
  demoDecisionReport.top_decision!,
  decision({
    id: "stop-tiktok", type: "إيقاف هدر", title: "اوقف تيك توك أو اخفضه للنص فورًا",
    do: "حوّل ميزانية تيك توك لفيسبوك اللي بيحقق مبيعات فعلية.",
    dont: "ما تكملش صرف على قناة خاسرة عشان الرسائل رخيصة.",
    why: "تيك توك خسرك ١٩٢٠٠ج الشهر ده: ٥٠٠ رسالة طلعت بيعين بس.",
    evidence: ["خسارة قناة ١٩٢٠٠ج", "بيعين من ٥٠٠ رسالة"],
    cost_egp: 0, expected_profit_egp: { low: 9600, mid: 19200, high: 28800 },
    expected_sales: { low: 2, mid: 4, high: 6 },
    assumptions: ["نفس أداء فيسبوك الحالي"],
    risk: "لو تيك توك بيبني وعي طويل المدى، اخفضه بدل إيقافه الكامل.",
    confidence: "عالية", impact_score: 80,
    tasks: [{ title: "اخفض ميزانية تيك توك وحوّلها لفيسبوك", owner: "إعلانات", due_days: 0, measure: "مبيعات القناة أسبوعيًا" }],
  }),
  decision({
    id: "reply-speed", type: "سد تسريب", title: "قلل زمن الرد من ٩٥ دقيقة لأقل من ٥ دقائق",
    do: "ردود جاهزة معتمدة وتنبيه فوري للرسائل الجديدة في أوقات الذروة.",
    dont: "ما تسيبش الرسالة تستنى لآخر اليوم.",
    why: "تحويلك ٢٠٪ بس، والرد البطيء بيضيع حجوزات جاهزة.",
    evidence: ["زمن رد ٩٥ دقيقة", "٩٠٠ رسالة شهريًا"],
    cost_egp: 3000, expected_profit_egp: { low: 32400, mid: 64800, high: 97200 },
    expected_sales: { low: 6, mid: 12, high: 18 },
    assumptions: ["رفع التحويل ٢–٦ نقاط"],
    risk: "جودة الرد لازم تفضل بشرية ومعتمدة.",
    confidence: "متوسطة", impact_score: 70,
    tasks: [{ title: "اعتمد قوالب الرد وشغّل التنبيهات", owner: "دعم", due_days: 3, measure: "زمن الرد والتحويل" }],
  }),
];

export const demoOffice = {
  agents: [
    { id: "manager", name: "المدير", role: "مدير النمو", department: "الإدارة", emoji: "👑", status: "working", current_task: "مراجعة قرار إعادة تنشيط العملاء القدام", desk: 1 },
    { id: "marketing", name: "التسويق", role: "استراتيجية تسويق", department: "التسويق", emoji: "🎯", status: "working", current_task: "خطة نمو الأسبوع على فيسبوك", desk: 2 },
    { id: "content", name: "المحتوى", role: "كاتب محتوى", department: "التسويق", emoji: "✍️", status: "waiting_approval", current_task: "محتوى ٧ أيام مستني اعتمادك", desk: 3 },
    { id: "ads", name: "الإعلانات", role: "مدير إعلانات", department: "الإعلانات", emoji: "📣", status: "working", current_task: "إيقاف هدر تيك توك وتحويل الميزانية", desk: 4 },
    { id: "sales", name: "المبيعات", role: "متابعة وحجوزات", department: "المبيعات", emoji: "💬", status: "working", current_task: "رسائل إعادة تنشيط ٤٥٠٠ عميل قديم", desk: 5 },
    { id: "support", name: "الدعم", role: "ردود العملاء", department: "المبيعات", emoji: "🎧", status: "idle", current_task: "جاهز لرسائل جديدة", desk: 6 },
    { id: "analytics", name: "التحليل", role: "محلل أرقام", department: "التحليل والمالية", emoji: "📊", status: "working", current_task: "حساب تكلفة الحجز والعائد", desk: 7 },
    { id: "finance", name: "المالية", role: "متابعة الربح", department: "التحليل والمالية", emoji: "💰", status: "idle", current_task: "مراجعة هامش العملية", desk: 8 },
  ] as OfficeAgent[],
  tasks: [
    { id: 1, agent_id: "sales", agent_name: "المبيعات", title: "رسالة إعادة تنشيط للعملاء القدام", result: "جهزت رسالة شخصية بعرض متابعة، هتتبعت على دفعات بعد اعتمادك.", status: "pending_approval", due_days: 1 },
    { id: 2, agent_id: "ads", agent_name: "الإعلانات", title: "إيقاف هدر تيك توك", result: "القناة خاسرة ١٩٢٠٠ج شهريًا. الاقتراح: تحويل الميزانية لفيسبوك.", status: "pending_approval", due_days: 0 },
    { id: 3, agent_id: "content", agent_name: "المحتوى", title: "تقويم محتوى الأسبوع", result: "٧ منشورات بزوايا مختلفة جاهزة لاعتمادك قبل الجدولة.", status: "pending_approval", due_days: 2 },
  ] as OfficeTask[],
  note: "ده مكتب براند مثال. في حسابك، مكتبك وفريقك وأوامرك واعتماداتك خاصة ببراندك ضمن باقتك.",
};
