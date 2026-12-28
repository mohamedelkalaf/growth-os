"use client";
import { useState } from "react";
import { useRouter } from "next/navigation";
import { api } from "@/lib/api";
import { demoRegister, demoLogin, isDemoDeployment, DEMO_NOTICE } from "@/lib/demo-account";
import { Shell, Card } from "@/components/Shell";

export default function Login() {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [business, setBusiness] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);

  async function register() {
    setBusy(true); setMsg("");
    try {
      if (isDemoDeployment()) {
        const acc = await demoRegister(business, email, password);
        setMsg(`اتعمل حساب التجربة المحلي لنشاط «${acc.business}». بدخّلك لوحة القيادة…`);
        router.push("/dashboard");
        return;
      }
      try {
        await api("/api/auth/register", { method: "POST", body: JSON.stringify({ Email: email, Password: password, BusinessName: business }) });
        await login();
      } catch {
        const acc = await demoRegister(business, email, password);
        setMsg(`السيرفر مش متاح، فاتعمل حساب تجربة محلي لنشاط «${acc.business}». بدخّلك لوحة القيادة…`);
        router.push("/dashboard");
      }
    } catch (e) { setMsg(e instanceof Error ? e.message : "تعذر إنشاء الحساب، راجع البيانات."); }
    finally { setBusy(false); }
  }

  async function login() {
    setBusy(true); setMsg("");
    try {
      if (isDemoDeployment()) {
        const acc = await demoLogin(email, password);
        setMsg(`أهلًا بيك في «${acc.business}». بدخّلك لوحة القيادة…`);
        router.push("/dashboard");
        return;
      }
      try {
        const out = await api<{ token: string }>("/api/auth/login", {
          method: "POST", body: JSON.stringify({ Email: email, Password: password }),
        });
        localStorage.setItem("growth_os_token", out.token);
        if (business) localStorage.setItem("growth_os_business", business);
        router.push("/dashboard");
      } catch {
        const acc = await demoLogin(email, password);
        setMsg(`السيرفر مش متاح، فدخلت بحساب التجربة المحلي لنشاط «${acc.business}».`);
        router.push("/dashboard");
      }
    } catch (e) { setMsg(e instanceof Error ? e.message : "بيانات الدخول غير صحيحة."); }
    finally { setBusy(false); }
  }

  return (
    <Shell title="الحساب والفريق" subtitle="حساب معزول لكل نشاط — المالك يعتمد، والأدمن والمحلل والمشاهد بصلاحيات مختلفة">
      <Card title="حساب نشاطك">
        <p className="muted">{DEMO_NOTICE}</p>
        <label>اسم النشاط<input value={business} onChange={(e) => setBusiness(e.target.value)} placeholder="مثال: ابو فاطمه للحلاقه" /></label>
        <label>البريد<input type="email" value={email} onChange={(e) => setEmail(e.target.value)} /></label>
        <label>كلمة المرور<input type="password" value={password} onChange={(e) => setPassword(e.target.value)} /></label>
        <button onClick={login} disabled={busy}>دخول</button>{" "}
        <button onClick={register} disabled={busy}>إنشاء حساب</button>
        {msg && <p>{msg}</p>}
      </Card>
    </Shell>
  );
}
