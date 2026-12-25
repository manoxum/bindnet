import { useQuery } from "@tanstack/react-query";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { countryFlag } from "@/lib/countries";
import { api } from "@/lib/api";
import { clientLabel, type HotspotClient } from "@/components/hotspot/HotspotClientsCard";
import { PolicyFields } from "@/components/vpn/PolicyFields";
import { useVpnAction, useVpnDevices, useVpnDynamicProfiles, useVpnOverview, VPN_KEYS } from "@/components/vpn/useVpn";
import { describePolicy, type VpnClientState, type VpnPolicy } from "@/components/vpn/vpn-types";
import { useState } from "react";

function stateBadge(state: VpnClientState) {
  if (state.source === "off") return <Badge variant="secondary">VPN desligada</Badge>;
  if (!state.policy.mode || state.policy.mode === "direct") return <Badge variant="outline">Direto</Badge>;
  if (state.error || state.slot < 0) return <Badge variant="destructive">Sem saída</Badge>;
  return state.ready ? <Badge variant="success">{state.country ? `${countryFlag(state.country)} ${state.country}` : "VPN"}</Badge> : <Badge variant="warning">A ligar…</Badge>;
}

// Política por dispositivo ligado ao hotspot; «Padrão» apaga a política própria.
export function VpnDevicesCard() {
  const devices = useVpnDevices();
  const overview = useVpnOverview();
  const dynamic = useVpnDynamicProfiles().data;
  const names = useQuery<HotspotClient[]>({
    queryKey: ["hotspot", "clients"],
    queryFn: () => api.get<HotspotClient[]>("/hotspot/clients"),
    refetchInterval: 15_000,
    retry: false,
  });
  const [editing, setEditing] = useState<{ mac: string; policy: VpnPolicy } | null>(null);
  const save = useVpnAction(
    ({ mac, policy }: { mac: string; policy: VpnPolicy }) => api.put(`/vpn/devices/${encodeURIComponent(mac)}`, policy),
    "Política do dispositivo guardada.",
    [VPN_KEYS.devices],
  );
  const clear = useVpnAction((mac: string) => api.del(`/vpn/devices/${encodeURIComponent(mac)}`), "Dispositivo volta à política padrão.", [VPN_KEYS.devices]);
  const live = devices.data?.live ?? [];
  const label = (mac: string) => {
    const client = (names.data ?? []).find((c) => c.mac === mac);
    return client ? clientLabel(client) : mac;
  };

  return (
    <Card>
      <CardHeader>
        <CardTitle>Dispositivos</CardTitle>
        <CardDescription>
          Dispositivos ligados agora ao hotspot e a saída de cada um. A política própria sobrepõe-se à padrão.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Dispositivo</TableHead>
              <TableHead className="hidden sm:table-cell">Estado</TableHead>
              <TableHead className="hidden lg:table-cell">Política</TableHead>
              <TableHead className="text-right">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {live.length === 0 && (
              <TableRow>
                <TableCell colSpan={4} className="py-8 text-center text-sm text-muted-foreground">
                  Nenhum dispositivo ligado (ou o hotspot está desligado).
                </TableCell>
              </TableRow>
            )}
            {live.map((state) => {
              const own = devices.data?.overrides[state.mac];
              const open = editing?.mac === state.mac;
              return (
                <TableRow key={state.mac}>
                  <TableCell>
                    <div className="font-medium">{label(state.mac)}</div>
                    <div className="font-mono text-xs text-muted-foreground"><span className="whitespace-nowrap">{state.ip}</span> · <span className="whitespace-nowrap">{state.mac}</span></div>
                    {state.exitIp && <div className="font-mono text-xs text-muted-foreground">saída {state.exitIp}</div>}
                    <div className="mt-1 sm:hidden">{stateBadge(state)}</div>
                  </TableCell>
                  <TableCell className="hidden sm:table-cell">{stateBadge(state)}</TableCell>
                  <TableCell className="hidden lg:table-cell">
                    {open ? (
                      <PolicyFields value={editing.policy} overview={overview.data} onChange={(policy) => setEditing({ mac: state.mac, policy })} />
                    ) : (
                      <span>{own ? describePolicy(own, dynamic) : `Padrão (${describePolicy(state.policy, dynamic)})`}</span>
                    )}
                  </TableCell>
                  <TableCell className="text-right">
                    <div className="flex flex-col items-end justify-end gap-1.5 sm:flex-row">
                      {open ? (
                        <>
                          <Button size="sm" disabled={save.isPending} onClick={() => save.mutate(editing, { onSuccess: () => setEditing(null) })}>Guardar</Button>
                          <Button size="sm" variant="outline" onClick={() => setEditing(null)}>Cancelar</Button>
                        </>
                      ) : (
                        <>
                          <Button size="sm" variant="outline" onClick={() => setEditing({ mac: state.mac, policy: own ?? { mode: "automatic" } })}>Alterar</Button>
                          <Button size="sm" variant="ghost" title="Voltar à política padrão" disabled={!own || clear.isPending} onClick={() => clear.mutate(state.mac)}>Padrão</Button>
                        </>
                      )}
                    </div>
                  </TableCell>
                </TableRow>
              );
            })}
          </TableBody>
        </Table>
        {editing && (
          <div className="mt-3 md:hidden">
            <PolicyFields value={editing.policy} overview={overview.data} onChange={(policy) => setEditing({ mac: editing.mac, policy })} />
          </div>
        )}
      </CardContent>
    </Card>
  );
}
