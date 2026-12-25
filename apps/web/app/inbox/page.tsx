"use client";
import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import { Shell, Card } from "@/components/Shell";

type Conv = { id: number; channel: string; customer: string; message: string; status: string };
type Draft = { id: number; body: string; status: string };

export default function Inbox() {
  const [items, setItems] = useState<Conv[]>([]);
  const [drafts, setDrafts] = useState<Draft[]>([]);
  const [customer, setCustomer] = useState("");
  const [message, setMessage] = useState("");
  const [channel, setChannel] = useState("whatsapp");
  async function load() {
    setItems(await api<Conv[]>("/api/inbox").catch(() => []));
    setDrafts(await api<Draft[]>("/api/replies").catch(() => []));
  }
  useEffect(() => { load(); }, []);
  async function add() {
    await api("/api/inbox", { method: "POST", body: JSON.stringify({ channel, customer, message }) });
    load();
  }
  async function draft(id: number) {
    await api(`/api/inbox/${id}/draft-reply`, { method: "POST", body: "{}" });
    load();
  }
  async function approve(id: number) {
    await api(`/api/replies/${id}/approve`, { method: "POST", body: "{}" });
    load();
  }
  return (
    <Shell title="صندوق الوارد الموحد">
      <Card title="رسالة جديدة">
        <select value={channel} onChange={(e) => setChannel(e.target.value)}>
          <option value="whatsapp">واتساب</option><option value="facebook">فيسبوك</option><option value="instagram">إنستجرام</option>
        </select>
        <input placeholder="اسم العميل" value={customer} onChange={(e) => setCustomer(e.target.value)} />
        <textarea placeholder="رسالة العميل" value={message} onChange={(e) => setMessage(e.target.value)} />
        <button onClick={add}>أضف للوارد</button>
      </Card>
      <Card title="المحادثات">
        {items.map((c) => (
          <p key={c.id}><b>{c.customer}</b> ({c.channel}) — {c.message}{" "}
            <button onClick={() => draft(c.id)}>رد ذكي</button></p>
        ))}
        {!items.length && <p className="muted">مفيش محادثات بعد، أو سجّل دخولك الأول.</p>}
      </Card>
      <Card title="مسودات الردود — اعتماد بشري قبل أي إرسال">
        {drafts.map((d) => (
          <p key={d.id}>{d.body} — <b>{d.status}</b>{" "}
            {d.status === "pending_approval" && <button onClick={() => approve(d.id)}>اعتمد</button>}</p>
        ))}
      </Card>
    </Shell>
  );
}
