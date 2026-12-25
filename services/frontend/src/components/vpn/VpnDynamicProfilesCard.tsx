import { useState } from "react";
import { Pencil, Plus, Trash2 } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { countryFlag } from "@/lib/countries";
import { api } from "@/lib/api";
import { DynamicSourcesEditor } from "@/components/vpn/DynamicSourcesEditor";
import { useVpnAction, useVpnDynamicProfiles, VPN_KEYS } from "@/components/vpn/useVpn";
import type { VpnDynamicProfile, VpnOverview } from "@/components/vpn/vpn-types";

const EMPTY: Omit<VpnDynamicProfile, "id"> & { id?: string } = { name: "", sources: [], providers: [] };

// Perfis dinâmicos: países e perfis .ovpn por ordem de prioridade + provedores
// permitidos. Ao dar um destes a um dispositivo, o painel escolhe o servidor
// aplicável no momento (a primeira fonte com saída disponível).
export function VpnDynamicProfilesCard({ overview }: { overview?: VpnOverview }) {
  const profiles = useVpnDynamicProfiles();
  const providers = overview?.providers ?? [];
  const [form, setForm] = useState<typeof EMPTY | null>(null);
  const [removing, setRemoving] = useState<VpnDynamicProfile | null>(null);
  const save = useVpnAction(
    (value: typeof EMPTY) => (value.id ? api.put(`/vpn/dynamic-profiles/${value.id}`, value) : api.post("/vpn/dynamic-profiles", value)),
    "Perfil dinâmico guardado.",
    [VPN_KEYS.dynamic],
  );
  const remove = useVpnAction((p: VpnDynamicProfile) => api.del(`/vpn/dynamic-profiles/${p.id}`), "Perfil dinâmico removido.", [VPN_KEYS.dynamic]);
  const toggleProvider = (id: string) =>
    form && setForm({ ...form, providers: form.providers.includes(id) ? form.providers.filter((p) => p !== id) : [...form.providers, id] });
  const describe = (p: VpnDynamicProfile) =>
    p.sources.map((s) => (s.kind === "country" ? `${countryFlag(s.value)} ${s.value}` : (overview?.profiles.find((o) => o.id === s.value)?.name ?? s.value))).join(" › ");

  return (
    <Card>
      <CardHeader>
        <CardTitle>Perfis dinâmicos</CardTitle>
        <CardDescription>
          Uma lista de países e de perfis .ovpn por ordem de prioridade, mais os provedores públicos permitidos. O dispositivo que usa o perfil
          sai pela primeira fonte com servidor disponível; se ela falhar, passa à seguinte.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        {(profiles.data ?? []).length === 0 && <p className="rounded-lg border border-dashed px-4 py-8 text-center text-sm text-muted-foreground">Nenhum perfil dinâmico criado.</p>}
        <ul className="space-y-2 empty:hidden">
          {(profiles.data ?? []).map((p) => (
            <li key={p.id} className="flex flex-col gap-2 rounded-lg border px-3 py-2 sm:flex-row sm:items-center sm:justify-between">
              <div className="min-w-0">
                <p className="font-medium">{p.name}</p>
                <p className="break-words text-xs text-muted-foreground">{describe(p)}</p>
              </div>
              <div className="flex shrink-0 flex-wrap items-center gap-1">
                {(p.providers.length ? p.providers : ["todos os provedores"]).map((id) => (
                  <Badge key={id} variant="outline">{providers.find((x) => x.id === id)?.name ?? id}</Badge>
                ))}
                <Button size="icon" variant="ghost" aria-label="Editar" onClick={() => setForm(p)}><Pencil className="h-4 w-4" /></Button>
                <Button size="icon" variant="ghost" aria-label="Remover" onClick={() => setRemoving(p)}><Trash2 className="h-4 w-4" /></Button>
              </div>
            </li>
          ))}
        </ul>
        <Button size="sm" variant="outline" onClick={() => setForm(EMPTY)}><Plus className="h-4 w-4" /> Novo perfil dinâmico</Button>
      </CardContent>
      <Dialog open={!!form} onOpenChange={(open) => { if (!open && !save.isPending) setForm(null); }}>
        <DialogContent className="sm:max-w-2xl">
          <DialogHeader>
            <DialogTitle>{form?.id ? "Editar perfil dinâmico" : "Novo perfil dinâmico"}</DialogTitle>
            <DialogDescription>Fontes por ordem de prioridade e provedores públicos permitidos.</DialogDescription>
          </DialogHeader>
          {form && (
            <div className="space-y-4">
              <div className="space-y-2">
              <Label htmlFor="vpn-dyn-name">Nome</Label>
              <Input id="vpn-dyn-name" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
            </div>
            <div className="space-y-2">
              <Label>Fontes, da maior para a menor prioridade</Label>
              <DynamicSourcesEditor value={form.sources} overview={overview} providers={form.providers} onChange={(sources) => setForm({ ...form, sources })} />
            </div>
            <div className="space-y-2">
              <Label>Provedores públicos permitidos (para as fontes de país)</Label>
              <div className="flex flex-wrap gap-4">
                {providers.map((p) => (
                  <label key={p.id} className="flex items-center gap-2 text-sm">
                    <input type="checkbox" checked={form.providers.includes(p.id)} onChange={() => toggleProvider(p.id)} />
                    {p.name}
                  </label>
                ))}
              </div>
              <p className="text-xs text-muted-foreground">Sem nenhum marcado, vale qualquer provedor. Os perfis .ovpn próprios não são afetados.</p>
            </div>
            </div>
          )}
          <DialogFooter>
            <Button variant="outline" disabled={save.isPending} onClick={() => setForm(null)}>Cancelar</Button>
            <Button disabled={save.isPending || !form || !form.name.trim() || form.sources.length === 0} onClick={() => form && save.mutate(form, { onSuccess: () => setForm(null) })}>
              Guardar
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
      <ConfirmDialog
        open={!!removing}
        onOpenChange={(open) => !open && setRemoving(null)}
        title="Remover perfil dinâmico?"
        description={`«${removing?.name ?? ""}» só pode ser removido se nenhum dispositivo nem o padrão do hotspot o usar.`}
        confirmLabel="Remover"
        variant="destructive"
        pending={remove.isPending}
        onConfirm={() => removing && remove.mutate(removing, { onSettled: () => setRemoving(null) })}
      />
    </Card>
  );
}
