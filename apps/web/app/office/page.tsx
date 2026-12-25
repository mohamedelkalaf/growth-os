"use client";
import { useCallback, useEffect, useState } from "react";
import { api, type OfficeAgent, type OfficeTask } from "@/lib/api";
import { Shell } from "@/components/Shell";

const demoBrand = {
  brand_name: "كابيتال دينتال", sector: "عيادات أسنان", area: "مدينة نصر",
  main_offer: "زراعة الأسنان", price_egp: 12000, margin_pct: 45, rating: 4.5,
  reviews_count: 1200, messages_month: 900, bookings_month: 180, sales_month: 54,
  revenue_month_egp: 648000, no_show_pct: 22, reply_minutes: 95, dormant_customers: 4500,
  channels: [
    { name: "فيسبوك", spend_egp: 40000, messages: 600, bookings: 120, sales: 40, revenue_egp: 480000 },
    { name: "تيك توك", spend_egp: 30000, messages: 500, bookings: 20, sales: 2, revenue_egp: 24000 },
  ],
  competitors: [{ name: "منافس أ", price_egp: 14000, rating: 4.4, area: "مدينة نصر" }],
  complaints: [{ topic: "انتظار طويل", count: 18 }],
};
const quickOrders = [
  "عاوز حملة إعلانات تجيب حجوزات الأسبوع ده",
  "رجعولي العملاء القدام على واتساب",
  "اعملولي محتوى الأسبوع",
  "راجعوا السعر والعرض قدام المنافسين",
  "عالجوا شكاوى الانتظار والتقييمات",
];
const statusLabel: Record<string, string> = {
  working: "بيشتغل دلوقتي", waiting_approval: "مستني اعتمادك", idle: "جاهز لأمرك",
};

export default function Office() {
  const [agents, setAgents] = useState<OfficeAgent[]>([]);
  const [tasks, setTasks] = useState<OfficeTask[]>([]);
  const [meeting, setMeeting] = useState<any>(null);
  const [usage, setUsage] = useState<any>(null);
  const [selected, setSelected] = useState<OfficeAgent | null>(null);
  const [command, setCommand] = useState(quickOrders[0]);
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const loggedIn = typeof window !== "undefined" && !!localStorage.getItem("growth_os_token");

  const load = useCallback(async () => {
    if (loggedIn) {
      try {
        const o: any = await api("/api/office");
        setAgents(o.agents); setTasks(o.tasks ?? []);
        setMeeting(o.meeting_room); setUsage(o.usage);
        return;
      } catch { /* fall through to demo */ }
    }
    const d: any = await api("/api/office/demo", {
      method: "POST", body: JSON.stringify({ command: "جهزوا خطة نمو الأسبوع", brand: demoBrand }),
    }).catch(() => null);
    if (d) { setAgents(d.agents); setTasks(d.tasks); setMsg(d.note); }
  }, [loggedIn]);

  useEffect(() => { load(); }, [load]);

  async function order() {
    setBusy(true); setMsg("");
    try {
      if (loggedIn) {
        const out: any = await api("/api/office/command", {
          method: "POST", body: JSON.stringify({ command }),
        });
        setTasks((t) => [...out.tasks, ...t]);
        setUsage((u: any) => ({ ...u, ...out.usage }));
        setMsg("الأمر اتوزع على الفريق، والنتائج مستنية اعتمادك في غرفة الاجتماعات.");
        load();
      } else {
        const d: any = await api("/api/office/demo", {
          method: "POST", body: JSON.stringify({ command, brand: demoBrand }),
        });
        setAgents(d.agents); setTasks(d.tasks);
        setMsg("دي معاينة حية. في حسابك، مكتبك وفريقك وأوامرك واعتماداتك خاصة ببراندك ضمن باقتك.");
      }
    } catch {
      setMsg("الـAPI مش شغال دلوقتي أو وصلت لحد أوامر باقتك. شغّل خدمة Go وجرّب تاني.");
    } finally { setBusy(false); }
  }

  async function decide(task: OfficeTask, action: "approve" | "reject") {
    if (!loggedIn || !task.id) {
      setTasks((ts) => ts.map((t) => t === task ? { ...t, status: action === "approve" ? "approved" : "rejected" } : t));
      return;
    }
    await api(`/api/office/tasks/${task.id}/${action}`, { method: "POST" }).catch(() => null);
    load();
  }

  const departments = [...new Set(agents.map((a) => a.department))];
  return (
    <Shell title="مكتب شركتك الافتراضي">
      <p className="muted big">فريق Agents شغال لبراندك: اديهم أمر، يتوزع مهام على الأقسام، ويرجع لك بنتائج وقرارات تعتمدها. كل عميل له مكتبه وفريقه وأوامره واعتماداته، ضمن حدود باقته.</p>

      <section className="command-bar">
        <input value={command} onChange={(e) => setCommand(e.target.value)}
          placeholder="اكتب أمرك للفريق… مثال: عاوز حملة تجيب حجوزات الأسبوع ده" />
        <button onClick={order} disabled={busy}>{busy ? "بيتوزع…" : "ادي الأمر للفريق"}</button>
      </section>
      <div className="quick-orders">
        {quickOrders.map((q) => <button key={q} onClick={() => setCommand(q)}>{q}</button>)}
      </div>
      {msg && <p className="muted">{msg}</p>}
      {usage && <p className="muted">باقتك {usage.plan}: {usage.agents_limit} Agents · أوامر {usage.commands_used}/{usage.commands_limit} الشهر ده</p>}

      <section className="office-floor" aria-label="مكتب افتراضي">
        {departments.map((dept) => (
          <div key={dept} className="room">
            <h3>{dept}</h3>
            <div className="desks">
              {agents.filter((a) => a.department === dept).map((a) => (
                <button key={a.id} className={`desk ${a.status}`} onClick={() => setSelected(a)}>
                  <span className="avatar">{a.emoji}</span>
                  <span className="desk-top" />
                  <b>{a.name}</b>
                  <em>{a.role}</em>
                  <span className={`status-dot ${a.status}`} />
                  <small>{statusLabel[a.status] ?? a.status}</small>
                </button>
              ))}
            </div>
          </div>
        ))}
        <div className="room meeting">
          <h3>غرفة الاجتماعات والقرارات</h3>
          <div className="meeting-table">
            <span>🪑</span><span>📋</span><span>🪑</span>
          </div>
          <p>قرارات مستنية اعتماد: <b>{meeting?.pending_decisions ?? tasks.filter((t) => t.status === "pending_approval").length}</b></p>
          <p>مهام مستنية اعتماد: <b>{meeting?.pending_tasks ?? tasks.filter((t) => t.status === "pending_approval").length}</b></p>
          {meeting?.latest_headline && <p className="muted">آخر قرار: {meeting.latest_headline}</p>}
        </div>
      </section>

      {selected && (
        <section className="card agent-detail">
          <h2>{selected.emoji} {selected.name} — {selected.role}</h2>
          <p>الحالة: <b>{statusLabel[selected.status] ?? selected.status}</b></p>
          <p className="muted">مهمته دلوقتي: {selected.current_task}</p>
          <p className="muted">قسم {selected.department}. اديله أمر من الشريط فوق وهيتوزع عليه لو من اختصاصه، والنتيجة ترجع لاعتمادك.</p>
        </section>
      )}

      <h2>نتائج الفريق — اعتمد أو ارفض</h2>
      {tasks.length === 0 && <p className="muted">لسه مفيش مهام. ادي أول أمر للفريق.</p>}
      {tasks.map((t, i) => (
        <article key={t.id || i} className="card task-result">
          <div className="decision-head">
            <span className="chip">{t.agent_name}</span>
            <span className={`chip ${t.status === "pending_approval" ? "" : "ghost"}`}>
              {t.status === "pending_approval" ? "مستنية اعتمادك" : t.status === "approved" ? "اعتمدتها ✓" : "رفضتها"}
            </span>
            <span className="chip ghost">خلال {t.due_days} يوم</span>
          </div>
          <h3>{t.title}</h3>
          <p className="muted">{t.result}</p>
          {t.status === "pending_approval" && (
            <div>
              <button onClick={() => decide(t, "approve")}>اعتمد</button>{" "}
              <button className="btn ghost-btn" onClick={() => decide(t, "reject")}>ارفض</button>
            </div>
          )}
        </article>
      ))}
    </Shell>
  );
}
