import { countryFlag } from "@/lib/countries";
import { Input } from "@/components/ui/input";
import { SelectNative } from "@/components/ui/select-native";
import { useVpnDynamicProfiles } from "@/components/vpn/useVpn";
import { MODE_LABELS, type VpnMode, type VpnOverview, type VpnPolicy } from "@/components/vpn/vpn-types";

interface PolicyFieldsProps {
  value: VpnPolicy;
  overview?: VpnOverview;
  onChange: (policy: VpnPolicy) => void;
  /** Esconde "Sem VPN" (ex.: não faz sentido num pedido que exige túnel). */
  allowDirect?: boolean;
}

// Editor de política de saída: modo + o campo que esse modo pede.
export function PolicyFields({ value, overview, onChange, allowDirect = true }: PolicyFieldsProps) {
  const dynamic = useVpnDynamicProfiles();
  const modes = (Object.keys(MODE_LABELS) as VpnMode[]).filter((m) => allowDirect || m !== "direct");
  return (
    <div className="grid gap-2 sm:grid-cols-2">
      <SelectNative
        aria-label="Modo de VPN"
        value={value.mode}
        onChange={(e) => onChange({ mode: e.target.value as VpnMode })}
      >
        {modes.map((mode) => (
          <option key={mode} value={mode}>
            {MODE_LABELS[mode]}
          </option>
        ))}
      </SelectNative>
      {value.mode === "dynamic" && (
        <SelectNative
          aria-label="Perfil dinâmico"
          value={value.dynamicId ?? ""}
          onChange={(e) => onChange({ mode: "dynamic", dynamicId: e.target.value })}
        >
          <option value="">Escolha um perfil dinâmico…</option>
          {(dynamic.data ?? []).map((d) => (
            <option key={d.id} value={d.id}>
              {d.name}
            </option>
          ))}
        </SelectNative>
      )}
      {value.mode === "profile" && (
        <SelectNative
          aria-label="Perfil"
          value={value.profileId ?? ""}
          onChange={(e) => onChange({ mode: "profile", profileId: e.target.value })}
        >
          <option value="">Escolha um perfil…</option>
          {(overview?.profiles ?? []).map((p) => (
            <option key={p.id} value={p.id}>
              {p.name} {p.country && `(${countryFlag(p.country)} ${p.country})`}
            </option>
          ))}
        </SelectNative>
      )}
      {value.mode === "server" && (
        <SelectNative
          aria-label="Servidor"
          value={value.serverId ?? ""}
          onChange={(e) => onChange({ mode: "server", serverId: e.target.value })}
        >
          <option value="">Escolha um servidor…</option>
          {(overview?.servers ?? []).slice(0, 200).map((s) => (
            <option key={s.id} value={s.id}>
              {countryFlag(s.country)} {s.country} · {s.ip} · {s.protocol}/{s.port}
            </option>
          ))}
        </SelectNative>
      )}
      {value.mode === "countries" && (
        <Input
          aria-label="Países"
          placeholder="JP, KR, US (códigos de 2 letras)"
          value={(value.countries ?? []).join(", ")}
          onChange={(e) =>
            onChange({ mode: "countries", countries: e.target.value.split(/[\s,;]+/).filter(Boolean) })
          }
        />
      )}
    </div>
  );
}
