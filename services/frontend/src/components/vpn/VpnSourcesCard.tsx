import { RefreshCw } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Switch } from "@/components/ui/switch";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { api } from "@/lib/api";
import { useOperations } from "@/components/tasks/useOperations";
import { useVpnAction, useVpnDiscovery, VPN_KEYS } from "@/components/vpn/useVpn";
import type { VpnOverview } from "@/components/vpn/vpn-types";

// Provedores públicos de descoberta (VPN Gate, VPNBook) e o catálogo de servidores.
export function VpnSourcesCard({ overview }: { overview?: VpnOverview }) {
  const toggle = useVpnAction(
    ({ id, enabled }: { id: string; enabled: boolean }) => api.post(`/vpn/providers/${encodeURIComponent(id)}`, { enabled }),
    "Provedor atualizado.",
  );
  // Corre em segundo plano no vpn-egress; o progresso aparece no painel do canto inferior direito.
  const discovery = useVpnDiscovery();
  const refresh = useVpnAction(
    () => api.post("/vpn/providers/refresh"),
    "Descoberta iniciada em segundo plano.",
    [VPN_KEYS.discovery],
  );
  const { showOperations } = useOperations();
  const searching = discovery.data?.state === "running";
  const retry = useVpnAction((id: string) => api.post(`/vpn/servers/${encodeURIComponent(id)}/retry`), "Espera retirada.");
  const servers = (overview?.servers ?? []).slice(0, 100);

  return (
    <Card>
      <CardHeader>
        <CardTitle>Fontes e servidores</CardTitle>
        <CardDescription>
          Servidores públicos descobertos automaticamente. Desativar um provedor impede novas escolhas, mas não derruba
          um túnel já ligado. Servidores públicos são instáveis: a disponibilidade varia.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-6">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex flex-wrap gap-4">
            {(overview?.providers ?? []).map((provider) => (
              <label key={provider.id} className="flex items-center gap-2 text-sm">
                <Switch
                  checked={provider.enabled}
                  disabled={toggle.isPending}
                  aria-label={provider.name}
                  onCheckedChange={(enabled) => toggle.mutate({ id: provider.id, enabled })}
                />
                {provider.name}
              </label>
            ))}
          </div>
          <Button variant="outline" disabled={refresh.isPending || searching} onClick={() => { showOperations(); refresh.mutate(undefined); }}>
            <RefreshCw className={`h-4 w-4 ${searching ? "animate-spin" : ""}`} /> {searching ? "A procurar…" : "Atualizar descoberta"}
          </Button>
        </div>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Servidor</TableHead>
              <TableHead>Estado</TableHead>
              <TableHead className="hidden sm:table-cell">Provedor</TableHead>
              <TableHead className="text-right">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {servers.length === 0 && (
              <TableRow>
                <TableCell colSpan={4} className="text-sm text-muted-foreground">Nenhum servidor descoberto ainda.</TableCell>
              </TableRow>
            )}
            {servers.map((server) => (
              <TableRow key={server.id}>
                <TableCell>
                  <div className="font-medium">{server.country || "??"} · {server.ip}</div>
                  <div className="text-xs text-muted-foreground">{server.protocol}/{server.port}</div>
                </TableCell>
                <TableCell>
                  {server.healthy ? <Badge variant="success">Ligado</Badge> : server.failures > 0 ? <Badge variant="warning">Falhou {server.failures}×</Badge> : <Badge variant="secondary">Por testar</Badge>}
                </TableCell>
                <TableCell className="hidden sm:table-cell">{server.provider}</TableCell>
                <TableCell className="text-right">
                  <Button size="sm" variant="outline" disabled={retry.isPending || server.healthy} onClick={() => retry.mutate(server.id)}>
                    Repetir
                  </Button>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </CardContent>
    </Card>
  );
}
