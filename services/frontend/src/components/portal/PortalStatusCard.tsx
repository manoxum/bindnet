import { Gauge, RefreshCw, Signal, Wifi, WifiOff } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { HotspotQuotaPeriodBars } from "@/components/hotspot/HotspotQuotaPeriodBars";
import { bytesToGB } from "@/components/hotspot/hotspot-limits-types";
import { ApiError } from "@/lib/api";
import type { usePortalMe } from "@/components/portal/usePortalQueries";

type Me = ReturnType<typeof usePortalMe>;

const modalityLabel = { credit: "Crédito pré-pago", quota: "Cota de dados" } as const;

function Fact({ icon: Icon, label, value }: { icon: typeof Wifi; label: string; value: string }) {
  return (
    <div className="rounded-2xl border border-white/10 bg-white/[0.04] p-4">
      <div className="flex items-center gap-2 text-sm text-[#8fa99f]">
        <Icon className="h-4 w-4 text-[#a8ee63]" />
        {label}
      </div>
      <p className="mt-2 text-lg font-semibold text-[#effff9]">{value}</p>
    </div>
  );
}

// Cartão principal do portal: estado da ligação e saldo do dispositivo.
export function PortalStatusCard({ me }: { me: Me }) {
  const connectionLabel = me.data?.blockedByCredit
    ? "Aguardando recarga"
    : me.data?.blocked
      ? "Conexão restrita"
      : "Conectado à rede";

  return (
    <div className="portal-reveal relative overflow-hidden rounded-3xl border border-white/10 bg-[#0b211b]/80 p-6 shadow-[0_24px_80px_rgba(0,0,0,0.32)] backdrop-blur-xl sm:p-9" style={{ animationDelay: "120ms" }}>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="flex items-center gap-2 text-sm font-medium text-[#8eb2a5]">
          <Signal className="h-4 w-4 text-[#a8ee63]" />
          Estado da conexão
        </p>
        {me.data && (
          <Badge
            className={cn(
              "px-3 py-1 text-sm",
              me.data.blocked ? "border-amber-300/30 bg-amber-300/10 text-amber-200" : "border-[#8beac7]/25 bg-[#8beac7]/10 text-[#b7f6df]",
            )}
          >
            {connectionLabel}
          </Badge>
        )}
      </div>

      {me.isLoading && (
        <div className="mt-9 space-y-4" aria-label="Carregando estado da conexão">
          <div className="shimmer h-4 w-36 rounded-full bg-white/10" />
          <div className="shimmer h-16 w-72 max-w-full rounded-2xl bg-white/10" />
          <div className="shimmer h-24 rounded-2xl bg-white/[0.06]" />
        </div>
      )}

      {me.isError && (
        <div className="mt-8 rounded-2xl border border-amber-200/20 bg-amber-200/[0.06] p-6">
          <WifiOff className="h-9 w-9 text-amber-200" />
          <h1 className="mt-4 text-2xl font-semibold tracking-tight">Não encontramos este dispositivo</h1>
          <p className="mt-2 max-w-lg text-base leading-relaxed text-[#a9beb7]">
            {me.error instanceof ApiError && me.error.status === 409
              ? "Reconecte-se ao Wi-Fi Bindnet e tente novamente. A identificação é feita automaticamente e não solicita dados do aparelho."
              : "O estado da sua conexão não pôde ser carregado agora. Tente novamente em alguns instantes."}
          </p>
          <Button variant="outline" className="mt-5 border-white/15 bg-white/[0.04] text-[#effff9] hover:bg-white/10 hover:text-white" onClick={() => me.refetch()}>
            <RefreshCw className="h-4 w-4" />
            Tentar novamente
          </Button>
        </div>
      )}

      {me.data && (
        <>
          <div className="mt-9">
            <p className="text-base text-[#91aaa1]">{me.data.alias || me.data.mac}</p>
            <h1 className="portal-display mt-2 text-5xl font-semibold leading-[1.05] sm:text-7xl">
              {me.data.limitType === "credit" ? (
                <>
                  {bytesToGB(me.data.balanceBytes).toFixed(2)}
                  <span className="ml-3 text-2xl font-medium text-[#9db7ae] sm:text-3xl">GB disponíveis</span>
                </>
              ) : (
                "Navegação liberada"
              )}
            </h1>
          </div>

          <div className="mt-8 grid gap-3 sm:grid-cols-2">
            <Fact icon={Wifi} label="Acesso" value={connectionLabel} />
            <Fact icon={Gauge} label="Modalidade" value={modalityLabel[me.data.limitType as keyof typeof modalityLabel] ?? "Sem limite de crédito"} />
          </div>

          {me.data.limitType === "quota" && (
            <div className="mt-4 rounded-2xl border border-white/10 bg-black/10 p-4 sm:p-5">
              <HotspotQuotaPeriodBars periods={me.data.quotaPeriods ?? []} />
            </div>
          )}
        </>
      )}
    </div>
  );
}
