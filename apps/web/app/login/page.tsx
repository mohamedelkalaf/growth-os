"use client";
import { useState } from "react";
import { useRouter } from "next/navigation";
import { api } from "@/lib/api";
import { Shell, Card } from "@/components/Shell";

export default function Login() {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [business, setBusiness] = useState("");
  const [msg, setMsg] = useState("");
  async function register() {
    try {
      await api("/api/auth/register", { method: "POST", body: JSON.stringify({ email, password, business_name: business }) });
      await login();
    } catch { setMsg("تعذر إنشاء الحساب، راجع البيانات أو جرّب تسجيل الدخول."); }
  }
  async function login() {
    try {
      const out = await api<{ token: string }>("/api/auth/login", {
        method: "POST", body: JSON.stringify({ email, password }),
      });
      localStorage.setItem("growth_os_token", out.token);
      router.push("/dashboard");
    } catch { setMsg("بيانات الدخول غير صحيحة أو الـAPI مش شغال."); }
  }
  return (
    <Shell title="تسجيل الدخول">
      <Card title="حساب نشاطك">
        <label>اسم النشاط<input value={business} onChange={(e) => setBusiness(e.target.value)} /></label>
        <label>البريد<input type="email" value={email} onChange={(e) => setEmail(e.target.value)} /></label>
        <label>كلمة المرور<input type="password" value={password} onChange={(e) => setPassword(e.target.value)} /></label>
        <button onClick={login}>دخول</button>{" "}
        <button onClick={register}>إنشاء حساب</button>
        {msg && <p>{msg}</p>}
      </Card>
    </Shell>
  );
}
