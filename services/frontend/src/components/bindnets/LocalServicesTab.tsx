import { useState } from "react";
import { Share2, Unplug } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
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
  const [target, setTarget] = useState<string | null>(null);
  const [removing, setRemoving] = useState<MeshExposure | null>(null);
  const data = overview.data;
  const zones = data?.zones ?? [];
  const exposuresByService = new Map<string, MeshExposure[]>();
  for (const item of data?.exposures ?? []) {
    exposuresByService.set(item.service, [...(exposuresByService.get(item.service) ?? []), item]);
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-col gap-3 rounded-md border p-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="min-w-0">
          <p className="text-sm font-medium">Exposição automática na malha</p>
          <p className="text-xs text-muted-foreground">
            {zones.length > 0
              ? `Cada serviço sob um TLD local fica acessível como <subdomínio>.${zones[0]} (ex.: admin.drcae.${zones[0]}). Painel, nginx-ui e MinIO ficam de fora; desligue para remover as automáticas.`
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

      {services.length === 0 ? (
        <EmptyState label="Nenhum serviço local no nginx-ui." />
      ) : (
        <div className="divide-y rounded-md border">
          {services.map((service) => {
            const exposed = exposuresByService.get(service.name) ?? [];
            return (
              <div key={service.name} className="grid gap-3 p-3 sm:grid-cols-[1fr_auto] sm:items-center">
                <div className="min-w-0 space-y-1">
                  <p className="truncate font-medium">{service.name}</p>
                  <p className="truncate text-xs text-muted-foreground">nginx-ui · {service.kind}</p>
                  {exposed.map((item) => (
                    <div key={item.fqdn} className="flex min-w-0 items-center gap-2 text-xs">
                      <Badge variant="success">malha{item.source === "auto" ? " · auto" : ""}</Badge>
                      <span className="truncate font-mono">{item.fqdn}</span>
                      {item.source === "manual" && (
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-6 w-6 shrink-0 text-muted-foreground hover:text-destructive"
                          onClick={() => setRemoving(item)}
                          aria-label={`Remover ${item.fqdn}`}
                        >
                          <Unplug className="h-3.5 w-3.5" />
                        </Button>
                      )}
                    </div>
                  ))}
                </div>
                {service.kind === "host" && (
                  <Button variant="outline" size="sm" onClick={() => setTarget(service.name)} disabled={zones.length === 0}>
                    <Share2 className="h-4 w-4" />
                    <span>Expor</span>
                  </Button>
                )}
              </div>
            );
          })}
        </div>
      )}

      <ExposeServiceDialog
        service={target}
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
