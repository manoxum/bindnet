import { Lock } from "lucide-react";
import { SelectNative } from "@/components/ui/select-native";
import { countryFlag } from "@/lib/countries";
import { api } from "@/lib/api";
import { useVpnAction, useVpnDevices, useVpnDynamicProfiles, useVpnSettings, VPN_KEYS } from "@/components/vpn/useVpn";
import { describePolicy, type VpnPolicy } from "@/components/vpn/vpn-types";

// Valores do seletor; o resto são ids de perfis dinâmicos («dyn-…»).
const DEFAULT = "__default";
const DIRECT = "__direct";
const AUTOMATIC = "__automatic";
const CUSTOM = "__custom";

function toValue(own?: VpnPolicy): string {
  if (!own) return DEFAULT;
  if (own.mode === "direct") return DIRECT;
  if (own.mode === "automatic") return AUTOMATIC;
  if (own.mode === "dynamic" && own.dynamicId) return own.dynamicId;
  return CUSTOM;
}

// Perfil de VPN do dispositivo - mesmo layout de OverviewItem/DeviceProfileSelect
// (DeviceOverviewTab.tsx). Guarda ao escolher. «Padrão» segue a política do
// hotspot; as políticas finas (servidor, perfil .ovpn) ficam na página VPN.
export function DeviceVpnSelect({ mac }: { mac: string }) {
  const devices = useVpnDevices();
  const settings = useVpnSettings();
  const dynamic = useVpnDynamicProfiles();
  const own = devices.data?.overrides[mac];
  const live = devices.data?.live?.find((c) => c.mac === mac);
  const set = useVpnAction(
    (value: string) => {
      if (value === DEFAULT) return api.del(`/vpn/devices/${encodeURIComponent(mac)}`);
      const policy: VpnPolicy =
        value === DIRECT ? { mode: "direct" } : value === AUTOMATIC ? { mode: "automatic" } : { mode: "dynamic", dynamicId: value };
      return api.put(`/vpn/devices/${encodeURIComponent(mac)}`, policy);
    },
    "Perfil de VPN do dispositivo guardado.",
    [VPN_KEYS.devices],
  );
  const list = dynamic.data ?? [];
  const value = toValue(own);
  const fallback = settings.data?.defaultPolicy;
  const off = settings.data && !settings.data.enabled;
  const hint = off
    ? "VPN do hotspot desligada"
    : live && live.policy.mode !== "direct" && live.source !== "off"
      ? live.error || live.slot < 0
        ? "Sem saída"
        : live.ready
          ? `Saída ${live.country ? `${countryFlag(live.country)} ${live.country}` : "VPN"}${live.exitIp ? ` · ${live.exitIp}` : ""}`
          : "A ligar…"
      : undefined;

  return (
    <div className="flex items-center gap-3 rounded-lg border border-border/60 bg-muted/30 px-3 py-2.5">
      <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-primary/10 text-primary">
        <Lock className="h-4 w-4" />
      </div>
      <div className="min-w-0 flex-1">
        <p className="text-xs text-muted-foreground">VPN{hint ? ` · ${hint}` : ""}</p>
        <SelectNative
          aria-label="Perfil de VPN"
          className="mt-1"
          value={value}
          disabled={set.isPending || devices.isLoading}
          onChange={(e) => set.mutate(e.target.value)}
        >
          <option value={DEFAULT}>Padrão do hotspot{fallback ? ` (${describePolicy(fallback, list)})` : ""}</option>
          <option value={DIRECT}>Sem VPN (direto)</option>
          <option value={AUTOMATIC}>Automática (qualquer servidor)</option>
          {list.map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}
          {value === CUSTOM && own && <option value={CUSTOM} disabled>{describePolicy(own, list)}</option>}
        </SelectNative>
      </div>
    </div>
  );
}
