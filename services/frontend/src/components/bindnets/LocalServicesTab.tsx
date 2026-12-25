import { useState } from "react";
import { Search, Share2, Unplug } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { EmptyState } from "@/components/bindnets/EmptyState";
import { ExposeServiceDialog } from "@/components/bindnets/ExposeServiceDialog";
import { useExposureMutations, useMeshExposures, type MeshExposure } from "@/lib/exposures";
import type { DiscoveredServer } from "@/lib/mesh";

// Serviços do nó local, com a exposição na malha: manual (por serviço) ou
// automática (subdomínio do TLD local + zona da malha).
export function LocalServicesTab({ services }: { services: DiscoveredServer[] }) {
  const overview = useMeshExposures();
  const { create, remove, setAuto } = useExposureMutations();
  const [target, setTarget] = useState<DiscoveredServer | null>(null);
  const [removing, setRemoving] = useState<MeshExposure | null>(null);
  const [query, setQuery] = useState("");
  const data = overview.data;
  const zones = data?.zones ?? [];
  const exposuresByService = new Map<string, MeshExposure[]>();
  for (const item of data?.exposures ?? []) {
    exposuresByService.set(item.service, [...(exposuresByService.get(item.service) ?? []), item]);
  }
  // Pesquisa pelo nome do serviço ou pelo nome com que está exposto na malha.
  const term = query.trim().toLowerCase();
  const visible = term
    ? services.filter(
        (service) =>
          service.name.includes(term) || (exposuresByService.get(service.name) ?? []).some((item) => item.fqdn.includes(term)),
      )
    : services;

  return (
    <div className="space-y-4">
      <div className="flex flex-col gap-3 rounded-lg border bg-card p-4 sm:flex-row sm:items-center sm:justify-between">
        <div className="min-w-0">
          <p className="text-sm font-medium">Exposição automática na malha</p>
          <p className="mt-1 max-w-3xl break-words text-xs leading-relaxed text-muted-foreground">
            {zones.length > 0
              ? `Cada serviço sob um TLD local fica acessível como <subdomínio>.${zones[0]} (ex.: admin.drcae.${zones[0]}). Painel, gestão do nginx e MinIO ficam de fora; desligue para remover as automáticas.`
              : "Defina a zona da malha (DOMAINS) em DNS para expor serviços."}
          </p>
        </div>
        <Switch
          checked={!!data?.autoExpose}
          disabled={!data || zones.length === 0 || setAuto.isPending}
          onCheckedChange={(checked) => setAuto.mutate(checked)}
          aria-label="Exposição automática na malha"
        />
      </div>

      <div className="relative sm:max-w-md">
        <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder={`Pesquisar ${services.length} serviços...`}
          className="pl-9"
          aria-label="Pesquisar serviços"
        />
      </div>

      {services.length === 0 ? (
        <EmptyState label="Nenhum serviço local no nginx." />
      ) : visible.length === 0 ? (
        <EmptyState label={`Nenhum serviço corresponde a "${query.trim()}".`} />
      ) : (
        <div className="divide-y rounded-lg border bg-card">
          {visible.map((service) => {
            const exposed = exposuresByService.get(service.name) ?? [];
            return (
              <div key={service.name} className="flex items-center gap-3 p-3">
                <div className="min-w-0 flex-1 space-y-1">
                  <p className="truncate font-medium">{service.name}</p>
                  <p className="truncate text-xs text-muted-foreground">nginx · {service.kind}</p>
                  {exposed.map((item) => (
                    <div key={item.fqdn} className="flex min-w-0 flex-wrap items-center gap-x-2 text-xs">
                      <Badge variant="success">malha{item.source === "auto" ? " · auto" : ""}</Badge>
                      <span className="min-w-0 break-all font-mono">{item.wildcard ? `${item.fqdn} · *.${item.fqdn}` : item.fqdn}</span>
                      {item.source === "manual" && (
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-8 w-8 shrink-0 text-muted-foreground hover:text-destructive"
                          onClick={() => setRemoving(item)}
                          aria-label={`Remover ${item.fqdn}`}
                        >
                          <Unplug className="h-3.5 w-3.5" />
                        </Button>
                      )}
                    </div>
                  ))}
                </div>
                <Button variant="outline" size="sm" onClick={() => setTarget(service)} disabled={zones.length === 0}>
                  <Share2 className="h-4 w-4" />
                  <span>Expor</span>
                </Button>
              </div>
            );
          })}
        </div>
      )}

      <ExposeServiceDialog
        service={target?.name ?? null}
        wildcard={target?.kind === "zona"}
        zones={zones}
        localTlds={data?.localTlds ?? []}
        pending={create.isPending}
        onClose={() => setTarget(null)}
        onSubmit={(body) => create.mutate(body, { onSuccess: () => setTarget(null) })}
      />
      <ConfirmDialog
        open={!!removing}
        onOpenChange={(open) => !open && setRemoving(null)}
        title="Remover exposição"
        description={removing ? `${removing.fqdn} deixa de responder nos Bindnets remotos.` : undefined}
        confirmLabel="Remover"
        variant="destructive"
        pending={remove.isPending}
        onConfirm={() => removing && remove.mutate(removing.fqdn, { onSuccess: () => setRemoving(null) })}
      />
    </div>
  );
}
