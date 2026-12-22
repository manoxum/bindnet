import { useState } from "react";
import { Link } from "react-router-dom";
import { ArrowRight, CheckCircle2, ShieldCheck } from "lucide-react";
import { PortalMessages } from "@/components/portal/PortalMessages";
import { PortalRedeemCard } from "@/components/portal/PortalRedeemCard";
import { PortalStatusCard } from "@/components/portal/PortalStatusCard";
import { usePortalMe } from "@/components/portal/usePortalQueries";
import { useRedeemVoucher } from "@/components/portal/usePortalMutations";
import { PortalVoucherQrScanner } from "@/components/portal/PortalVoucherQrScanner";
import { BrandMark } from "@/components/BrandMark";

// Superfície pública exclusiva de bindnet.local.com. O dispositivo é
// identificado pelo IP de origem no backend, nunca por login ou por um
// MAC fornecido pelo browser.
export function PortalPage() {
  const me = usePortalMe();
  const redeem = useRedeemVoucher();
  const [code, setCode] = useState("");
  const [scannerOpen, setScannerOpen] = useState(false);

  function onRedeem(value = code) {
    if (!value.trim()) return;
    redeem.mutate(value.trim().toUpperCase(), { onSuccess: () => setCode("") });
  }

  return (
    <div className="portal-surface relative min-h-screen overflow-hidden bg-[#06120f] text-[#e9fff6]">
      <div aria-hidden="true" className="portal-grid pointer-events-none absolute inset-0 opacity-35" />
      <div aria-hidden="true" className="float-slow absolute -left-28 top-20 h-80 w-80 rounded-full bg-[#43d69b]/15 blur-3xl" />
      <div aria-hidden="true" className="float-slower absolute -right-36 bottom-0 h-96 w-96 rounded-full bg-[#b8f24a]/10 blur-3xl" />

      <main className="relative mx-auto flex min-h-screen w-full max-w-6xl flex-col px-4 py-5 sm:px-6 sm:py-8 lg:px-8">
        <header className="portal-reveal flex items-center justify-between border-b border-white/10 pb-5">
          <div className="flex items-center gap-3">
            <BrandMark className="h-11 w-11 shadow-[0_0_28px_rgba(168,238,99,0.14)]" />
            <div>
              <p className="text-xl font-semibold tracking-tight">bindnet</p>
              <p className="text-xs font-medium text-[#8eaaa0]">Portal da rede</p>
            </div>
          </div>
          <div className="flex items-center gap-2 rounded-full border border-[#75dfb8]/20 bg-[#75dfb8]/[0.07] px-3.5 py-1.5 text-sm font-medium text-[#a6e9d0]">
            <span className="h-2 w-2 animate-pulse rounded-full bg-[#a8ee63] shadow-[0_0_10px_#a8ee63]" />
            bindnet.local.com
          </div>
        </header>

        <div className="portal-reveal mt-5" style={{ animationDelay: "70ms" }}>
          <PortalMessages />
        </div>

        <section className="my-auto grid gap-4 py-5 sm:py-8 lg:grid-cols-[1.4fr_0.9fr] lg:gap-6">
          <PortalStatusCard me={me} />

          <aside className="grid content-start gap-4">
            <PortalRedeemCard
              code={code}
              onCodeChange={setCode}
              deviceReady={!!me.data}
              pending={redeem.isPending}
              onRedeem={() => onRedeem()}
              onScan={() => setScannerOpen(true)}
            />

            <Link
              to="/ca"
              className="portal-reveal group flex items-center gap-4 rounded-2xl border border-white/10 bg-white/[0.045] p-5 text-[#ecfff7] transition-all duration-200 hover:-translate-y-0.5 hover:border-[#8beac7]/30 hover:bg-white/[0.075]"
              style={{ animationDelay: "250ms" }}
            >
              <span className="flex h-12 w-12 shrink-0 items-center justify-center rounded-xl border border-[#8beac7]/20 bg-[#8beac7]/10 text-[#9cf0cf]">
                <ShieldCheck className="h-6 w-6" />
              </span>
              <span className="min-w-0 flex-1">
                <span className="block text-base font-semibold">Certificado da rede</span>
                <span className="mt-0.5 block text-sm leading-snug text-[#91aaa1]">Evite avisos de segurança nos endereços internos.</span>
              </span>
              <ArrowRight className="h-5 w-5 text-[#718b82] transition-transform group-hover:translate-x-1 group-hover:text-[#b8f24a]" />
            </Link>
          </aside>
        </section>

        <footer className="portal-reveal flex flex-col gap-3 border-t border-white/10 pt-5 text-sm text-[#728d83] sm:flex-row sm:items-center sm:justify-between" style={{ animationDelay: "300ms" }}>
          <span className="flex items-center gap-2">
            <CheckCircle2 className="h-4 w-4 text-[#78d9b5]" />
            Identificação automática e segura pela rede local
          </span>
          <span>Bindnet · conectividade sob seu controle</span>
        </footer>
      </main>

      <PortalVoucherQrScanner
        open={scannerOpen}
        onOpenChange={setScannerOpen}
        onScan={(scanned) => {
          setCode(scanned);
          onRedeem(scanned);
        }}
      />
    </div>
  );
}
