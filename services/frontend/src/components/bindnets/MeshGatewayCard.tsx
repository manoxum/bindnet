import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { DoorOpen, ExternalLink } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { Label } from "@/components/ui/label";
import { SelectNative } from "@/components/ui/select-native";
import type { TunnelConfig, TunnelResource } from "@/components/tunnels/types";
import { api, ApiError } from "@/lib/api";

interface MeshGateway {
  accountId: string;
  resourceId: number;
  publicUrl: string;
  localDomain: string;
  active: boolean;
}

function errorMessage(error: unknown, fallback: string) {
  return error instanceof ApiError || error instanceof Error ? error.message : fallback;
}

// Escolhe o túnel Pangolin que serve de entrada pública deste Bindnet: os
// vizinhos recebem o endereço pela descoberta e usam-no para chegar aos
// serviços daqui quando não há canal direto (ou quando o direto falha).
export function MeshGatewayCard() {
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [accountId, setAccountId] = useState("");
  const [resourceId, setResourceId] = useState("");
  const [confirm, setConfirm] = useState<"select" | "clear" | null>(null);

  const gateway = useQuery({ queryKey: ["mesh", "gateway"], queryFn: () => api.get<MeshGateway>("/mesh/gateway") });
  const accounts = useQuery({
    queryKey: ["tunnels", "accounts"],
    queryFn: () => api.get<TunnelConfig[]>("/tunnels/accounts"),
    enabled: editing,
  });
  const resources = useQuery({
    queryKey: ["tunnels", accountId, "resources"],
    queryFn: () => api.get<TunnelResource[]>(`/tunnels/accounts/${encodeURIComponent(accountId)}/resources`, { timeoutMs: 25000 }),
    enabled: editing && !!accountId,
  });
  const candidates = (resources.data ?? []).filter((item) => item.managed && item.mode === "http" && item.fullDomain);
  const resource = candidates.find((item) => String(item.resourceId) === resourceId);

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["mesh", "gateway"] });
    queryClient.invalidateQueries({ queryKey: ["tunnels", accountId, "resources"] });
  };
  const select = useMutation({
    mutationFn: () =>
      api.put(`/tunnels/accounts/${encodeURIComponent(accountId)}/resources/${resourceId}/mesh-gateway`),
    onSuccess: () => {
      toast.success("Túnel Pangolin definido como entrada deste Bindnet.");
      setEditing(false);
      setConfirm(null);
      refresh();
    },
    onError: (error) => toast.error(errorMessage(error, "Falha ao usar o túnel como entrada")),
  });
  const clear = useMutation({
    mutationFn: () => api.del("/mesh/gateway"),
    onSuccess: () => {
      toast.success("Este Bindnet deixou de anunciar o gateway Pangolin.");
      setConfirm(null);
      refresh();
    },
    onError: (error) => toast.error(errorMessage(error, "Falha ao remover o gateway")),
  });

  const current = gateway.data;
  const retarget = resource && resource.localDomain !== current?.localDomain;

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <DoorOpen className="h-4 w-4" />
          Entrada pela internet (Pangolin)
        </CardTitle>
        <CardDescription>
          Os Bindnets vizinhos recebem este endereço na descoberta e usam-no para chegar aos serviços daqui quando
          estão longe ou quando nenhum canal direto responde.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        {current?.publicUrl ? (
          <div className="flex flex-col gap-3 rounded-lg border px-3 py-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="min-w-0">
              <a href={current.publicUrl} target="_blank" rel="noreferrer" className="flex min-w-0 items-center gap-1 break-all font-mono text-sm hover:underline">
                {current.publicUrl}
                <ExternalLink className="h-3 w-3 shrink-0" />
              </a>
              <p className="text-xs text-muted-foreground">
                {current.active ? "Gateway ativo no nginx." : "À espera de o site do gateway ficar ativo no nginx."} Recurso #
                {current.resourceId}, destino {current.localDomain}.
              </p>
            </div>
            <div className="flex gap-2">
              <Button size="sm" variant="outline" onClick={() => setEditing(true)}>
                Trocar
              </Button>
              <Button size="sm" variant="outline" className="text-destructive hover:text-destructive" onClick={() => setConfirm("clear")}>
                Remover
              </Button>
            </div>
          </div>
        ) : (
          !editing && (
            <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
              <p className="text-sm text-muted-foreground">Nenhum túnel escolhido: só os vizinhos na mesma rede chegam aqui.</p>
              <Button size="sm" onClick={() => setEditing(true)}>
                Escolher túnel
              </Button>
            </div>
          )
        )}

        {editing && (
          <div className="grid gap-3 sm:grid-cols-2">
            <div className="space-y-2">
              <Label htmlFor="gateway-account">Conta Pangolin</Label>
              <SelectNative
                id="gateway-account"
                value={accountId}
                onChange={(event) => {
                  setAccountId(event.target.value);
                  setResourceId("");
                }}
              >
                <option value="">{accounts.isLoading ? "A carregar..." : "Selecione"}</option>
                {(accounts.data ?? []).map((item) => (
                  <option key={item.id} value={item.id}>
                    {item.name || item.id}
                  </option>
                ))}
              </SelectNative>
            </div>
            <div className="space-y-2">
              <Label htmlFor="gateway-resource">Túnel (recurso HTTP)</Label>
              <SelectNative
                id="gateway-resource"
                value={resourceId}
                disabled={!accountId || resources.isLoading}
                onChange={(event) => setResourceId(event.target.value)}
              >
                <option value="">{resources.isLoading ? "A carregar..." : "Selecione"}</option>
                {candidates.map((item) => (
                  <option key={item.resourceId} value={item.resourceId}>
                    {item.name} — {item.fullDomain}
                  </option>
                ))}
              </SelectNative>
            </div>
            {resource?.sso && (
              <p className="text-xs text-warning sm:col-span-2">
                Este recurso pede login (SSO). Desative a autenticação dele no Pangolin: os Bindnets vizinhos acedem sem
                login.
              </p>
            )}
            {retarget && (
              <p className="text-xs text-muted-foreground sm:col-span-2">
                O destino deste recurso ({resource?.localDomain || "sem domínio local"}) passa a ser o gateway da malha;
                o serviço que ele publicava deixa de responder por este endereço.
              </p>
            )}
            <div className="flex justify-end gap-2 sm:col-span-2">
              <Button variant="outline" size="sm" onClick={() => setEditing(false)}>
                Cancelar
              </Button>
              <Button size="sm" disabled={!resource || resource.sso} onClick={() => setConfirm("select")}>
                Usar como entrada
              </Button>
            </div>
          </div>
        )}
      </CardContent>
      <ConfirmDialog
        open={confirm === "select"}
        onOpenChange={(open) => !open && setConfirm(null)}
        title="Usar este túnel como entrada do Bindnet"
        description={`https://${resource?.fullDomain ?? ""} passa a entregar no gateway da malha deste Bindnet e é anunciado aos vizinhos.${retarget ? " O destino atual do recurso é substituído." : ""}`}
        confirmLabel="Usar como entrada"
        pending={select.isPending}
        onConfirm={() => select.mutate()}
      />
      <ConfirmDialog
        open={confirm === "clear"}
        onOpenChange={(open) => !open && setConfirm(null)}
        title="Deixar de usar o gateway"
        description="Os vizinhos deixam de receber este endereço e o site do gateway sai do nginx. O recurso no Pangolin não é alterado."
        confirmLabel="Remover"
        variant="destructive"
        pending={clear.isPending}
        onConfirm={() => clear.mutate()}
      />
    </Card>
  );
}
