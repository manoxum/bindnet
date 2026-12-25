import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus, RefreshCw, ExternalLink } from "lucide-react";
import { toast } from "sonner";
import { api, ApiError } from "@/lib/api";
import { usePageHeader } from "@/hooks/usePageHeader";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Switch } from "@/components/ui/switch";
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from "@/components/ui/card";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { NginxSiteEditor } from "@/components/nginx/NginxSiteEditor";
import { managedLabel, type NginxCheck, type NginxSite } from "@/lib/nginx";

function errorMessage(error: unknown, fallback: string) {
  return error instanceof ApiError && error.message ? error.message : fallback;
}

// Gestão básica do nginx de borda (substitui o antigo nginx-ui). Também
// aberta diretamente em https://nginx.local.com.
export function NginxPage() {
  usePageHeader({
    title: "Nginx",
    description: "Sites do nginx de borda: única entrada do servidor (portas 80/443).",
  });
  const qc = useQueryClient();
  const [editing, setEditing] = useState<string | null | undefined>(undefined);
  const [removing, setRemoving] = useState<NginxSite | null>(null);

  const sites = useQuery({ queryKey: ["nginx", "sites"], queryFn: () => api.get<NginxSite[]>("/nginx/sites") });
  const check = useQuery({ queryKey: ["nginx", "check"], queryFn: () => api.get<NginxCheck>("/nginx/check") });
  const refresh = () => {
    void qc.invalidateQueries({ queryKey: ["nginx"] });
  };

  const toggle = useMutation({
    mutationFn: (site: NginxSite) =>
      api.post(`/nginx/sites/${encodeURIComponent(site.name)}/${site.enabled ? "disable" : "enable"}`),
    onSuccess: refresh,
    onError: (e) => toast.error(errorMessage(e, "O nginx recusou a alteração.")),
  });
  const reload = useMutation({
    mutationFn: () => api.post("/nginx/reload"),
    onSuccess: () => {
      toast.success("Nginx validado e recarregado.");
      refresh();
    },
    onError: (e) => toast.error(errorMessage(e, "Falha ao recarregar o nginx.")),
  });
  const remove = useMutation({
    mutationFn: (site: NginxSite) => api.del(`/nginx/sites/${encodeURIComponent(site.name)}`),
    onSuccess: () => {
      setRemoving(null);
      refresh();
    },
    onError: (e) => toast.error(errorMessage(e, "Não foi possível remover o site.")),
  });

  return (
    <div className="space-y-5">
      <Card>
        <CardHeader className="flex flex-col gap-4 space-y-0 md:flex-row md:items-start md:justify-between">
          <div className="min-w-0 space-y-1">
            <CardTitle>Estado do nginx</CardTitle>
            <CardDescription>Resultado de nginx -t no container de borda.</CardDescription>
          </div>
          <div className="flex flex-wrap gap-2">
            <Button size="sm" variant="outline" onClick={() => reload.mutate()} disabled={reload.isPending}>
              <RefreshCw className="h-4 w-4" /> Validar e recarregar
            </Button>
            <Button size="sm" onClick={() => setEditing(null)}>
              <Plus className="h-4 w-4" /> Novo site
            </Button>
          </div>
        </CardHeader>
        <CardContent className="space-y-2">
          {check.data ? (
            <>
              <div className="flex flex-wrap gap-2">
                <Badge variant={check.data.running ? "success" : "destructive"}>
                  {check.data.running ? "em execução" : "parado"}
                </Badge>
                <Badge variant={check.data.valid ? "secondary" : "destructive"}>
                  {check.data.valid ? "configuração válida" : "configuração com erros"}
                </Badge>
              </div>
              {check.data.output && (
                <pre className="max-h-40 overflow-auto whitespace-pre-wrap rounded-md border bg-muted/50 p-3 text-xs [overflow-wrap:anywhere]">{check.data.output}</pre>
              )}
            </>
          ) : (
            <p className="text-sm text-muted-foreground">{check.isError ? "Nginx indisponível." : "A verificar..."}</p>
          )}
        </CardContent>
      </Card>

      {sites.isError && <p className="text-sm text-destructive">Não foi possível listar os sites.</p>}
      <div className="space-y-3">
        {(sites.data ?? []).map((site) => (
          <div key={site.name} className="flex flex-col gap-3 rounded-lg border bg-card p-4 sm:flex-row sm:items-center">
            <div className="min-w-0 flex-1">
              <p className="font-medium [overflow-wrap:anywhere]">
                {site.name}
                <span className="ml-2 text-xs font-normal text-muted-foreground">{managedLabel(site.managedBy)}</span>
              </p>
              <div className="mt-1 flex flex-wrap gap-x-3 gap-y-1 text-xs text-muted-foreground">
                {site.serverNames.length === 0 && <span>sem server_name</span>}
                {site.serverNames.map((host) =>
                  host.includes("*") || host.startsWith("~") || host === "_" ? (
                    <span key={host} className="break-all font-mono">{host}</span>
                  ) : (
                    <a key={host} href={`https://${host}`} target="_blank" rel="noreferrer" className="inline-flex min-w-0 items-center gap-1 break-all py-0.5 font-mono hover:text-foreground hover:underline">
                      {host} <ExternalLink className="h-3 w-3 shrink-0" />
                    </a>
                  ),
                )}
              </div>
            </div>
            <div className="flex shrink-0 items-center gap-2">
              <Switch
                id={`site-${site.name}`}
                checked={site.enabled}
                disabled={toggle.isPending}
                onCheckedChange={() => toggle.mutate(site)}
                className="mr-auto sm:mr-2"
                aria-label={site.enabled ? "Desativar site" : "Ativar site"}
              />
              <Button variant="outline" size="sm" onClick={() => setEditing(site.name)}>
                Editar
              </Button>
              <Button variant="ghost" size="sm" disabled={site.enabled} onClick={() => setRemoving(site)}>
                Remover
              </Button>
            </div>
          </div>
        ))}
        {sites.data?.length === 0 && (
          <p className="rounded-lg border border-dashed p-8 text-center text-sm text-muted-foreground">Nenhum site.</p>
        )}
      </div>

      {editing !== undefined && <NginxSiteEditor name={editing} onClose={() => setEditing(undefined)} onSaved={refresh} />}
      <ConfirmDialog
        open={!!removing}
        onOpenChange={(open) => !open && setRemoving(null)}
        title={`Remover ${removing?.name ?? ""}?`}
        description="O arquivo do site desativado é apagado. Esta ação não pode ser desfeita."
        confirmLabel="Remover"
        variant="destructive"
        pending={remove.isPending}
        onConfirm={() => removing && remove.mutate(removing)}
      />
    </div>
  );
}
