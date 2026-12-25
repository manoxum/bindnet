import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { AppWindow, ExternalLink, RefreshCw } from "lucide-react";
import { toast } from "sonner";
import { api, ApiError } from "@/lib/api";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { appStatusLabel, parseConflict, type AppConflict, type CompatibleApp } from "@/lib/apps";
import { ReplaceSiteDialog } from "./ReplaceSiteDialog";

function errorMessage(error: unknown, fallback: string) {
  return error instanceof ApiError && error.message ? error.message : fallback;
}

// Aplicações compatíveis com o Bindnet. O backend varre a rede wnet; para
// cada aplicação com deploy e sem integração, "Integrar" cria o domínio
// local, o certificado, o site no nginx e, se a aplicação usar a API,
// entrega-lhe um token sem expiração (revogável).
export function ApplicationsTab() {
  const qc = useQueryClient();
  const [removing, setRemoving] = useState<CompatibleApp | null>(null);
  const [conflict, setConflict] = useState<{ app: CompatibleApp; conflict: AppConflict } | null>(null);
  const apps = useQuery({
    queryKey: ["integration-apps"],
    queryFn: () => api.get<CompatibleApp[]>("/integrations/apps"),
  });
  const refresh = () => {
    void qc.invalidateQueries({ queryKey: ["integration-apps"] });
    void qc.invalidateQueries({ queryKey: ["integration-tokens"] });
  };
  const integrate = useMutation({
    mutationFn: ({ app, replace }: { app: CompatibleApp; replace?: boolean }) =>
      api.post<CompatibleApp>(`/integrations/apps/${app.id}/integrate`, replace ? { replace: true } : undefined),
    onSuccess: (app) => {
      setConflict(null);
      if (app.status === "integrated") toast.success(`${app.name} integrada em ${app.url}.`);
      else toast.warning(`${app.name}: domínio criado, mas o token não foi entregue. ${app.lastError ?? ""}`);
      refresh();
    },
    onError: (e, { app }) => {
      const found = parseConflict(e);
      if (found) setConflict({ app, conflict: found });
      else toast.error(errorMessage(e, "Não foi possível integrar a aplicação."));
    },
  });
  const remove = useMutation({
    mutationFn: (app: CompatibleApp) => api.del(`/integrations/apps/${app.id}`),
    onSuccess: () => {
      setRemoving(null);
      refresh();
    },
    onError: (e) => toast.error(errorMessage(e, "Não foi possível remover a integração.")),
  });

  return (
    <div className="space-y-4">
      <div className="flex flex-col gap-3 rounded-lg border bg-card p-5 sm:flex-row sm:items-center sm:justify-between">
        <div className="min-w-0">
          <h2 className="text-base font-semibold">Aplicações</h2>
          <p className="mt-1 max-w-3xl text-sm text-muted-foreground">
            Aplicações compatíveis com o Bindnet. As que já têm deploy na rede wnet podem ser integradas com um clique:
            domínio local, certificado, site no nginx e token de acesso.
          </p>
        </div>
        <Button size="sm" variant="outline" className="shrink-0 self-start" onClick={refresh} disabled={apps.isFetching}>
          <RefreshCw className="h-4 w-4" /> Procurar
        </Button>
      </div>
      {apps.isError && (
        <p role="alert" className="text-sm text-destructive">
          {errorMessage(apps.error, "Não foi possível procurar as aplicações.")}
        </p>
      )}
      {apps.isLoading && <p className="text-sm text-muted-foreground">A procurar aplicações...</p>}
      {(apps.data ?? []).map((app) => (
        <div key={app.id} className="flex flex-col gap-3 rounded-lg border bg-card p-4 lg:flex-row lg:items-start">
          <AppWindow className="mt-0.5 hidden h-4 w-4 shrink-0 text-muted-foreground lg:block" />
          <div className="min-w-0 flex-1 space-y-1">
            <p className="flex flex-wrap items-center gap-2 font-medium">
              {app.name}
              <Badge
                variant={app.status === "integrated" ? "success" : app.status === "pair_failed" ? "destructive" : "secondary"}
              >
                {appStatusLabel[app.status]}
              </Badge>
            </p>
            <p className="text-sm text-muted-foreground">{app.description}</p>
            {app.container && (
              <p className="break-all font-mono text-xs text-muted-foreground">
                {app.container}
                {app.running ? "" : " (parado)"}
              </p>
            )}
            {app.url && (
              <a href={app.url} target="_blank" rel="noreferrer" className="inline-flex max-w-full items-center gap-1 break-all py-0.5 text-sm text-muted-foreground hover:text-foreground hover:underline">
                {app.url} <ExternalLink className="h-3 w-3 shrink-0" />
              </a>
            )}
            {!!app.replacedSites?.length && (
              <p className="text-xs text-muted-foreground">
                Substituiu o site manual {app.replacedSites.join(", ")} (desativado; volta ao remover a integração).
              </p>
            )}
            {app.lastError && <p className="text-xs text-destructive [overflow-wrap:anywhere]">{app.lastError}</p>}
            {app.status === "not_installed" && (
              <p className="text-xs text-muted-foreground">
                Faça o deploy de {app.repository} ligado à rede wnet para a poder integrar.
              </p>
            )}
          </div>
          <div className="flex shrink-0 gap-2">
            {app.status !== "not_installed" && (
              <Button
                size="sm"
                onClick={() => integrate.mutate({ app })}
                disabled={integrate.isPending || !app.running}
                variant={app.status === "integrated" ? "outline" : "default"}
              >
                {integrate.isPending && integrate.variables?.app.id === app.id
                  ? "A integrar..."
                  : app.status === "available"
                    ? "Integrar"
                    : "Reintegrar"}
              </Button>
            )}
            {(app.status === "integrated" || app.status === "pair_failed") && (
              <Button size="sm" variant="ghost" onClick={() => setRemoving(app)}>
                Remover
              </Button>
            )}
          </div>
        </div>
      ))}
      <ReplaceSiteDialog
        appName={conflict?.app.name}
        conflict={conflict?.conflict ?? null}
        pending={integrate.isPending}
        onCancel={() => setConflict(null)}
        onConfirm={() => conflict && integrate.mutate({ app: conflict.app, replace: true })}
      />
      <ConfirmDialog
        open={!!removing}
        onOpenChange={(open) => !open && setRemoving(null)}
        title={`Remover a integração de ${removing?.name ?? ""}?`}
        description={`O site e o domínio local deixam de existir e o token entregue à aplicação é revogado.${
          removing?.replacedSites?.length ? ` O site ${removing.replacedSites.join(", ")} volta a ser ativado.` : ""
        }`}
        confirmLabel="Remover"
        variant="destructive"
        pending={remove.isPending}
        onConfirm={() => removing && remove.mutate(removing)}
      />
    </div>
  );
}
