import { KeyRound, RadioTower, ServerCog } from "lucide-react";
import { BrandMark } from "@/components/BrandMark";

const highlights = [
  { icon: RadioTower, title: "Hotspot e dispositivos", text: "Quem está ligado, com que limites." },
  { icon: ServerCog, title: "DNS e serviços internos", text: "Nomes e sites locais sob controlo." },
  { icon: KeyRound, title: "Certificados locais", text: "HTTPS confiável em toda a rede." },
];

// Painel de marca do login (só ≥ lg): sempre escuro, independente do tema.
export function LoginShowcase() {
  return (
    <section className="login-reveal relative hidden overflow-hidden bg-[#06201a] text-emerald-50 lg:flex lg:flex-col lg:justify-between lg:p-14 xl:p-20">
      <div aria-hidden="true" className="admin-login-grid absolute inset-0 opacity-40" />
      <div aria-hidden="true" className="float-slow absolute -left-24 top-1/3 h-96 w-96 rounded-full bg-emerald-400/20 blur-3xl" />
      <div aria-hidden="true" className="float-slower absolute -bottom-32 right-0 h-[26rem] w-[26rem] rounded-full bg-lime-300/10 blur-3xl" />

      <header className="relative flex items-center gap-3">
        <BrandMark className="h-11 w-11" />
        <span className="text-xl font-semibold tracking-tight">bindnet</span>
      </header>

      <div className="relative max-w-xl">
        <h1 className="text-5xl font-semibold leading-[1.05] tracking-tight xl:text-6xl">
          A sua rede,
          <br />
          <span className="bg-gradient-to-r from-emerald-300 to-lime-200 bg-clip-text text-transparent">sem pontos cegos.</span>
        </h1>
        <p className="mt-6 text-lg leading-relaxed text-emerald-100/70">
          Um único painel para acompanhar o acesso, as políticas de tráfego, os nomes internos e a confiança digital.
        </p>
        <ul className="stagger mt-10 grid gap-3">
          {highlights.map(({ icon: Icon, title, text }) => (
            <li key={title} className="flex items-center gap-4 rounded-xl border border-white/10 bg-white/[0.04] p-4 backdrop-blur">
              <span className="flex h-11 w-11 shrink-0 items-center justify-center rounded-lg bg-emerald-300/10 text-emerald-300">
                <Icon className="h-5 w-5" />
              </span>
              <span>
                <span className="block text-base font-medium">{title}</span>
                <span className="block text-sm text-emerald-100/60">{text}</span>
              </span>
            </li>
          ))}
        </ul>
      </div>

      <footer className="relative flex items-center gap-2 text-sm text-emerald-100/50">
        <span className="h-2 w-2 animate-pulse rounded-full bg-emerald-300" />
        Operação local protegida
      </footer>
    </section>
  );
}
