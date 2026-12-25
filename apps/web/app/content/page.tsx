"use client";
import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import { Shell, Card } from "@/components/Shell";

type Item = { id: number; title: string; body: string; channel: string; scheduled_at: string; status: string };

export default function Content() {
  const [items, setItems] = useState<Item[]>([]);
  const [title, setTitle] = useState("");
  const [body, setBody] = useState("");
  async function load() { setItems(await api<Item[]>("/api/content").catch(() => [])); }
  useEffect(() => { load(); }, []);
  async function add() {
    await api("/api/content", { method: "POST", body: JSON.stringify({ title, body, channel: "facebook", scheduled_at: "غدًا" }) });
    load();
  }
  async function publish(id: number) {
    await api(`/api/content/${id}/publish`, { method: "POST", body: "{}" });
    load();
  }
  return (
    <Shell title="المحتوى والجدولة">
      <Card title="منشور جديد">
        <input placeholder="العنوان" value={title} onChange={(e) => setTitle(e.target.value)} />
        <textarea placeholder="نص المنشور" value={body} onChange={(e) => setBody(e.target.value)} />
        <button onClick={add}>جدول المنشور</button>
      </Card>
      <Card title="المنشورات">
        {items.map((i) => (
          <p key={i.id}><b>{i.title}</b> — {i.body} <span className="muted">({i.channel}، {i.scheduled_at}، {i.status})</span>{" "}
            <button onClick={() => publish(i.id)}>اعتمد للنشر</button></p>
        ))}
        {!items.length && <p className="muted">مفيش محتوى بعد، أو سجّل دخولك الأول.</p>}
      </Card>
    </Shell>
  );
}
