import { useState } from "react";
import { ArrowDown, ArrowUp, Globe, KeyRound, Plus, X } from "lucide-react";
import { countryLabel } from "@/lib/countries";
import { Button } from "@/components/ui/button";
import { SelectNative } from "@/components/ui/select-native";
import type { VpnOverview, VpnSource } from "@/components/vpn/vpn-types";

interface Props {
  value: VpnSource[];
  overview?: VpnOverview;
  onChange: (sources: VpnSource[]) => void;
  /** Provedores marcados no perfil: só mostra países que algum deles tenha (vazio = todos). */
  providers?: string[];
}

// Lista ordenada de fontes (países e perfis .ovpn): a de cima tem a prioridade
// mais alta; só se não houver saída nela se tenta a seguinte.
export function DynamicSourcesEditor({ value, overview, onChange, providers = [] }: Props) {
  const [country, setCountry] = useState("");
  const [profileId, setProfileId] = useState("");
  const profiles = overview?.profiles ?? [];
  // Só países com servidor descoberto (e do provedor escolhido, se houver filtro).
  const known = Array.from(
    new Set(
      (overview?.servers ?? [])
        .filter((srv) => providers.length === 0 || providers.includes(srv.provider))
        .map((srv) => srv.country.toUpperCase())
        .filter((c) => /^[A-Z]{2}$/.test(c)),
    ),
  ).sort();
  const has = (kind: VpnSource["kind"], v: string) => value.some((s) => s.kind === kind && s.value === v);
  const add = (source: VpnSource) => !has(source.kind, source.value) && onChange([...value, source]);
  const move = (index: number, delta: number) => {
    const next = [...value];
    [next[index], next[index + delta]] = [next[index + delta], next[index]];
    onChange(next);
  };
  const label = (source: VpnSource) =>
    source.kind === "country" ? countryLabel(source.value) : `Perfil ${profiles.find((p) => p.id === source.value)?.name ?? source.value}`;

  return (
    <div className="space-y-3">
      <ol className="space-y-1.5">
        {value.length === 0 && <li className="text-sm text-muted-foreground">Adicione pelo menos uma fonte.</li>}
        {value.map((source, index) => (
          <li key={`${source.kind}:${source.value}`} className="flex items-center gap-2 rounded-md border bg-muted/30 px-2 py-1.5 text-sm">
            <span className="w-5 text-center text-xs font-semibold text-muted-foreground">{index + 1}</span>
            {source.kind === "country" ? <Globe className="h-4 w-4 text-muted-foreground" /> : <KeyRound className="h-4 w-4 text-muted-foreground" />}
            <span className="min-w-0 flex-1 truncate">{label(source)}</span>
            <Button type="button" variant="ghost" size="icon" className="h-9 w-9" aria-label="Subir prioridade" disabled={index === 0} onClick={() => move(index, -1)}>
              <ArrowUp className="h-4 w-4" />
            </Button>
            <Button type="button" variant="ghost" size="icon" className="h-9 w-9" aria-label="Descer prioridade" disabled={index === value.length - 1} onClick={() => move(index, 1)}>
              <ArrowDown className="h-4 w-4" />
            </Button>
            <Button type="button" variant="ghost" size="icon" className="h-9 w-9" aria-label="Remover fonte" onClick={() => onChange(value.filter((_, i) => i !== index))}>
              <X className="h-4 w-4" />
            </Button>
          </li>
        ))}
      </ol>
      <div className="grid gap-2 sm:grid-cols-2">
        <div className="flex gap-2">
          <SelectNative aria-label="País" value={country} onChange={(e) => setCountry(e.target.value)}>
            <option value="">{known.length ? "País encontrado nas fontes…" : "Nenhum país descoberto ainda"}</option>
            {known.filter((c) => !has("country", c)).map((c) => (
              <option key={c} value={c}>{countryLabel(c)}</option>
            ))}
          </SelectNative>
          <Button type="button" variant="outline" disabled={!country} onClick={() => { add({ kind: "country", value: country }); setCountry(""); }}>
            <Plus className="h-4 w-4" /> País
          </Button>
        </div>
        <div className="flex gap-2">
          <SelectNative aria-label="Perfil OVPN" value={profileId} onChange={(e) => setProfileId(e.target.value)}>
            <option value="">Perfil OVPN importado…</option>
            {profiles.filter((p) => !has("profile", p.id)).map((p) => (
              <option key={p.id} value={p.id}>{p.name} {p.country && `(${p.country})`}</option>
            ))}
          </SelectNative>
          <Button type="button" variant="outline" disabled={!profileId} onClick={() => { add({ kind: "profile", value: profileId }); setProfileId(""); }}>
            <Plus className="h-4 w-4" /> Perfil
          </Button>
        </div>
      </div>
    </div>
  );
}
