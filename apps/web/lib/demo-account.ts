// Local trial account for the frontend-only GitHub Pages deployment.
// Stored only in this browser (localStorage). The password itself is never
// stored: only a salted SHA-256 hash is kept, to check the login locally.
// This is NOT production auth — real accounts live in the Go API.
export type DemoAccount = { business: string; email: string; salt: string; hash: string; created: string };

const KEY = "growth_os_demo_accounts";
export const DEMO_NOTICE =
  "وضع تجربة: الحساب ده محلي في متصفحك بس، مش على سيرفر. كلمة المرور مش بتتحفظ كنص. في النسخة الكاملة الحساب بيبقى على السيرفر بصلاحيات وعزل كامل.";

export function isDemoDeployment(): boolean {
  return typeof window !== "undefined" && window.location.hostname.endsWith("github.io");
}

function load(): Record<string, DemoAccount> {
  try { return JSON.parse(localStorage.getItem(KEY) || "{}"); } catch { return {}; }
}
function save(all: Record<string, DemoAccount>) { localStorage.setItem(KEY, JSON.stringify(all)); }

async function hashPassword(salt: string, password: string): Promise<string> {
  const data = new TextEncoder().encode(`${salt}:${password}`);
  if (crypto?.subtle) {
    const buf = await crypto.subtle.digest("SHA-256", data);
    return [...new Uint8Array(buf)].map((b) => b.toString(16).padStart(2, "0")).join("");
  }
  // Fallback (non-secure context): simple non-reversible mix, still no plaintext.
  let h1 = 0xdeadbeef, h2 = 0x41c6ce57;
  for (const b of data) { h1 = Math.imul(h1 ^ b, 2654435761); h2 = Math.imul(h2 ^ b, 1597334677); }
  return `${(h2 >>> 0).toString(16)}${(h1 >>> 0).toString(16)}`;
}

function startSession(acc: DemoAccount) {
  localStorage.setItem("growth_os_business", acc.business);
  localStorage.setItem("growth_os_demo_session", JSON.stringify({ business: acc.business, email: acc.email, mode: "local-trial" }));
  localStorage.setItem("growth_os_token", "demo-local-trial");
}

export async function demoRegister(business: string, email: string, password: string): Promise<DemoAccount> {
  const name = business.trim(), mail = email.trim().toLowerCase();
  if (!name) throw new Error("اكتب اسم النشاط الأول.");
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(mail)) throw new Error("اكتب بريد إلكتروني صحيح.");
  if (password.length < 6) throw new Error("كلمة المرور لازم تبقى ٦ حروف على الأقل.");
  const all = load();
  if (all[mail]) throw new Error("البريد ده له حساب تجربة محلي قبل كده — دوس «دخول» بنفس كلمة المرور.");
  const salt = [...crypto.getRandomValues(new Uint8Array(16))].map((b) => b.toString(16).padStart(2, "0")).join("");
  const acc: DemoAccount = { business: name, email: mail, salt, hash: await hashPassword(salt, password), created: new Date().toISOString() };
  all[mail] = acc; save(all); startSession(acc);
  return acc;
}

export async function demoLogin(email: string, password: string): Promise<DemoAccount> {
  const mail = email.trim().toLowerCase();
  const acc = load()[mail];
  if (!acc) throw new Error("مفيش حساب تجربة محلي بالبريد ده في المتصفح ده — دوس «إنشاء حساب» الأول.");
  if ((await hashPassword(acc.salt, password)) !== acc.hash) throw new Error("كلمة المرور مش مطابقة لحساب التجربة المحلي.");
  startSession(acc);
  return acc;
}
