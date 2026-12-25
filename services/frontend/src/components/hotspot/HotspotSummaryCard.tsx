import { lazy, Suspense } from "react";
import { Flag, Globe, Hash, Lock, Router, Unlock, Waves, Wifi, type LucideIcon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from "@/components/ui/card";
import { HotspotSummaryActions } from "@/components/hotspot/HotspotSummaryActions";
import { HotspotWifiQr } from "@/components/hotspot/HotspotWifiQr";
import { HotspotGuestScreenDialog } from "@/components/hotspot/HotspotGuestScreenDialog";
import {
  HotspotInterfaceQuickSwitch,
  type InterfaceQuickSwitchOption,
} from "@/components/hotspot/HotspotInterfaceQuickSwitch";

// Carregado sob demanda: puxa o ApexCharts (~170KB gzip), que so faz
// sentido pagar em paginas de hotspot, nao no bundle principal
// carregado em toda rota do painel.
const HotspotGlobalSpeedPanel = lazy(() =>
  import("@/components/hotspot/HotspotGlobalSpeedPanel").then((m) => ({ default: m.HotspotGlobalSpeedPanel })),
);

// Mesmas duas opções de WIFI_OPEN aceitas pelo backend (ver
// hotspot_config_store.go) - "false" mantém WPA2 com a senha já salva,
// "true" derruba a exigência de senha (ver RULE.md).
const SECURITY_OPTIONS: InterfaceQuickSwitchOption[] = [
  { value: "false", label: "WPA2 (com senha)" },
  { value: "true", label: "Livre (sem senha)" },
];

interface HotspotSummaryCardProps {
  config: Record<string, string>;
  running: boolean;
  // "starting" = o serviço do hotspot está vivo mas o AP ainda não
  // subiu (ou caiu e está a ser retentado). O worker reporta isto
  // separado de ligado/desligado de propósito — mostrá-lo como
  // "ligado", como se fazia antes, era o que dava a impressão de que o
  // painel não reconhecia que o hotspot tinha parado.
  starting?: boolean;
  startPending: boolean;
  stopPending: boolean;
  recoverPending: boolean;
  onStart: () => void;
  onStop: () => void;
  onRecover: () => void;
  onEdit: () => void;
  currentBand?: string;
  currentChannel?: string;
  currentInternetInterface?: string;
  wifiInterfaceOptions: InterfaceQuickSwitchOption[];
  internetInterfaceOptions: InterfaceQuickSwitchOption[];
  onQuickSwitchInterface: (field: "WIFI_INTERFACE" | "INTERNET_INTERFACE" | "WIFI_OPEN", value: string) => void;
  quickSwitchPending?: boolean;
}

// autoValue mostra "auto (valor real)" quando o campo esta configurado
// como "auto" e ja existe um valor real resolvido pelo worker (vindo do
// status do hotspot rodando); caso contrario mostra so o valor
// configurado, sem inventar um "real" quando o hotspot esta parado.
function autoValue(configured: string | undefined, resolved: string | undefined): string {
  if (configured === "auto" && resolved) {
    return `auto (${resolved})`;
  }
  return configured ?? "";
}

// Compacto de proposito (icone menor, menos padding, texto menor): o
// espaco poupado aqui sobra pro painel geral de velocidade
// (HotspotGlobalSpeedPanel) a direita, no mesmo CardContent.
function ConfigItem({ icon: Icon, label, value }: { icon: LucideIcon; label: string; value: string }) {
  return (
    <div className="flex items-center min-w-0 gap-2 rounded-lg border px-2.5 py-2">
      <div className="flex h-7 w-7 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground">
        <Icon className="h-3.5 w-3.5" />
      </div>
      <div className="min-w-0">
        <p className="truncate text-xs leading-tight text-muted-foreground">{label}</p>
        <p className="mt-0.5 line-clamp-2 break-words text-sm font-medium leading-tight" title={value}>{value || "—"}</p>
      </div>
    </div>
  );
}

// Mostra a configuração atualmente aplicada (a que está em vigor no hotspot,
// não a do formulário ainda não salvo) e um QR para conectar direto pelo celular.
export function HotspotSummaryCard({
  config,
  running,
  starting = false,
  startPending,
  stopPending,
  recoverPending,
  onStart,
  onStop,
  onRecover,
  onEdit,
  currentBand,
  currentChannel,
  currentInternetInterface,
  wifiInterfaceOptions,
  internetInterfaceOptions,
  onQuickSwitchInterface,
  quickSwitchPending,
}: HotspotSummaryCardProps) {
  const ssid = config.WIFI_SSID ?? "";
  const password = config.WIFI_PASSWORD ?? "";
  const open = config.WIFI_OPEN === "true";

  return (
    <Card>
      <CardHeader className="flex flex-col gap-4 space-y-0 border-b pb-5 xl:flex-row xl:items-start xl:justify-between">
        <div className="flex items-start gap-3">
          <div className="min-w-0">
            <CardTitle>Configuração atual</CardTitle>
            <CardDescription>Valores em vigor no hotspot neste momento.</CardDescription>
          </div>
          <Badge variant={starting ? "default" : running ? "success" : "secondary"}>
            {starting ? "a iniciar…" : running ? "ligado" : "desligado"}
          </Badge>
        </div>
        <HotspotSummaryActions
          running={running}
          startPending={startPending}
          stopPending={stopPending}
          recoverPending={recoverPending}
          onStart={onStart}
          onStop={onStop}
          onRecover={onRecover}
          onEdit={onEdit}
        />
      </CardHeader>
      <CardContent className="flex flex-col gap-5 pt-5 lg:flex-row lg:items-start">
        {ssid && (open || password) && (
          <div className="mx-auto flex w-full max-w-60 shrink-0 flex-col gap-2 lg:mx-0">
            <HotspotWifiQr ssid={ssid} password={password} open={open} />
            <HotspotGuestScreenDialog ssid={ssid} password={password} open={open} />
          </div>
        )}
        <div className="flex w-full min-w-0 flex-1 flex-col gap-4">
        <div className="grid grid-cols-1 gap-2 min-[360px]:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-4">
          {/* o nome da rede é o mais comprido: ocupa a linha até haver 4 colunas */}
          <div className="col-span-full 2xl:col-span-2"><ConfigItem icon={Wifi} label="SSID" value={ssid} /></div>
          <HotspotInterfaceQuickSwitch
            icon={open ? Unlock : Lock}
            label="Segurança"
            value={open ? "true" : "false"}
            options={SECURITY_OPTIONS}
            onChange={(value) => onQuickSwitchInterface("WIFI_OPEN", value)}
            disabled={quickSwitchPending}
          />
          <HotspotInterfaceQuickSwitch
            icon={Router}
            label="Interface Wi-Fi"
            value={config.WIFI_INTERFACE ?? ""}
            options={wifiInterfaceOptions}
            onChange={(value) => onQuickSwitchInterface("WIFI_INTERFACE", value)}
            disabled={quickSwitchPending}
          />
          <HotspotInterfaceQuickSwitch
            icon={Globe}
            label="Interface de internet"
            value={config.INTERNET_INTERFACE ?? ""}
            displayValue={autoValue(config.INTERNET_INTERFACE, currentInternetInterface)}
            options={internetInterfaceOptions}
            onChange={(value) => onQuickSwitchInterface("INTERNET_INTERFACE", value)}
            disabled={quickSwitchPending}
          />
          <ConfigItem icon={Flag} label="País" value={config.WIFI_COUNTRY ?? ""} />
          <ConfigItem
            icon={Waves}
            label="Banda"
            value={autoValue(config.WIFI_FREQ_BAND, currentBand ? `${currentBand}GHz` : undefined)}
          />
          <ConfigItem icon={Hash} label="Canal" value={autoValue(config.WIFI_CHANNEL, currentChannel)} />
        </div>
          <Suspense fallback={<div className="h-full min-h-[140px] w-full animate-pulse rounded-xl bg-muted/30" />}>
            <HotspotGlobalSpeedPanel />
          </Suspense>
        </div>
      </CardContent>
    </Card>
  );
}
