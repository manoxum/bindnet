import { useState } from "react";
import { RefreshCw } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { SelectNative } from "@/components/ui/select-native";
import { Switch } from "@/components/ui/switch";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { countryFlag } from "@/lib/countries";
import { api } from "@/lib/api";
import { useOperations } from "@/components/tasks/useOperations";
import { useVpnAction, useVpnDiscovery, VPN_KEYS } from "@/components/vpn/useVpn";
import { VpnJantitSource } from "@/components/vpn/VpnJantitSource";
import { UseServerDialog } from "@/components/vpn/UseServerDialog";
import type { VpnOverview, VpnServer } from "@/components/vpn/vpn-types";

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
  const retry = useVpnAction((id: string) => api.post(`/vpn/servers/${encodeURIComponent(id)}/retry`), "Teste agendado.", [VPN_KEYS.overview, VPN_KEYS.discovery]);
  const [using, setUsing] = useState<VpnServer | null>(null);
  const [providerFilter, setProviderFilter] = useState("");
  const matchingServers = (overview?.servers ?? []).filter((server) => !providerFilter || server.provider === providerFilter);
  const servers = matchingServers.slice(0, 100);

  const serverState = (server: VpnOverview["servers"][number]) => (
    <>
          {server.testing ? <Badge variant="secondary">A testar…</Badge>
            : server.queued ? <Badge variant="secondary">Na fila</Badge>
            : server.healthy ? <Badge variant="success">Funciona</Badge>
            : server.failures > 0 ? <span title={server.error}><Badge variant="warning">Falhou {server.failures}×</Badge></span>
            : <Badge variant="secondary">Por testar</Badge>}
    </>
  );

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
          <div className="flex flex-wrap gap-x-5 gap-y-3">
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
          <Button size="sm" variant="outline" className="shrink-0" disabled={refresh.isPending || searching} onClick={() => { showOperations(); refresh.mutate(undefined); }}>
            <RefreshCw className={`h-4 w-4 ${searching ? "animate-spin" : ""}`} /> {searching ? "A procurar…" : "Atualizar descoberta"}
          </Button>
        </div>
        <p className="max-w-3xl text-xs text-muted-foreground">
          RiseupVPN e CoopVPN (beta) obtêm certificados automaticamente, sem conta nem CAPTCHA.
          Ative as fontes pretendidas e atualize a descoberta. Só um teste de ligação confirma que um servidor funciona.
        </p>
        <VpnJantitSource />
        <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
          <label htmlFor="vpn-provider-filter" className="space-y-1.5 text-sm sm:w-64">
            <span>Filtrar por provedor</span>
            <SelectNative id="vpn-provider-filter" value={providerFilter} onChange={(e) => setProviderFilter(e.target.value)}>
              <option value="">Todos os provedores</option>
              {(overview?.providers ?? []).map((provider) => <option key={provider.id} value={provider.id}>{provider.name}</option>)}
            </SelectNative>
          </label>
          <p className="text-xs text-muted-foreground">{servers.length} de {matchingServers.length} servidor(es)</p>
        </div>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Servidor</TableHead>
              <TableHead className="hidden sm:table-cell">Estado</TableHead>
              <TableHead className="hidden sm:table-cell">Provedor</TableHead>
              <TableHead className="text-right">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {servers.length === 0 && (
              <TableRow>
                <TableCell colSpan={4} className="py-8 text-center text-sm text-muted-foreground">Nenhum servidor descoberto ainda.</TableCell>
              </TableRow>
            )}
            {servers.map((server) => (
              <TableRow key={server.id}>
                <TableCell>
                  <div className="font-medium">{countryFlag(server.country)} {server.country || "??"} · {server.ip}</div>
                  <div className="text-xs text-muted-foreground">{server.protocol}/{server.port}</div>
                  <div className="mt-1 sm:hidden">{serverState(server)}</div>
                </TableCell>
                <TableCell className="hidden sm:table-cell">{serverState(server)}</TableCell>
                <TableCell className="hidden sm:table-cell">{overview?.providers.find((provider) => provider.id === server.provider)?.name ?? server.provider}</TableCell>
                <TableCell>
                  <div className="flex justify-end gap-1.5">
                  <Button size="sm" disabled={!server.enabled} onClick={() => setUsing(server)}>
                    Usar
                  </Button>
                  <Button size="sm" variant="outline" disabled={retry.isPending || server.testing || server.queued} onClick={() => retry.mutate(server.id)}>
                    Repetir
                  </Button>
                  </div>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
        {using && <UseServerDialog server={using} onClose={() => setUsing(null)} />}
      </CardContent>
    </Card>
  );
}
