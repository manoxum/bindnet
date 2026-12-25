import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { ScanSearch } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { DeviceIdentifyModal } from "@/components/hotspot/DeviceIdentifyModal";
import { HotspotDeviceBlockActions } from "@/components/hotspot/HotspotDeviceBlockActions";
import type { HotspotKnownDevice } from "@/components/hotspot/useHotspotQueries";
import type { HotspotBlockMode } from "@/components/hotspot/useHotspotMutations";

interface HotspotKnownDevicesCardProps {
  devices: HotspotKnownDevice[];
  blockedMacs: Set<string>;
  blockPendingMac?: string;
  unblockPendingMac?: string;
  onBlock: (mac: string, mode: HotspotBlockMode) => void;
  onUnblock: (mac: string) => void;
}

function deviceLabel(device: HotspotKnownDevice) {
  return device.alias || device.deviceName || device.vendor || "dispositivo desconhecido";
}

// Mesmo padrão de listagem/ações da aba "Conectados"
// (HotspotClientsCard.tsx), mas cobrindo todo dispositivo que já
// apareceu na lista de clientes ao vivo alguma vez (ver
// recordDeviceSeen no backend), não só os conectados agora. Bloquear/
// cortar tráfego funcionam por MAC mesmo desconectado (bloqueio
// preventivo); "Identificar" exige o dispositivo conectado agora, já
// que depende de dados ao vivo (fingerprint DHCP) para um resultado
// útil.
export function HotspotKnownDevicesCard({
  devices,
  blockedMacs,
  blockPendingMac,
  unblockPendingMac,
  onBlock,
  onUnblock,
}: HotspotKnownDevicesCardProps) {
  const navigate = useNavigate();
  const [identifyMac, setIdentifyMac] = useState<string | null>(null);
  const identifyDevice = devices.find((device) => device.mac === identifyMac);

  return (
    <Card>
      <CardHeader>
        <CardTitle>Todos os dispositivos ({devices.length})</CardTitle>
      </CardHeader>
      <CardContent>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Dispositivo</TableHead>
              <TableHead className="hidden xl:table-cell">MAC</TableHead>
              <TableHead className="hidden 2xl:table-cell">Primeira vez</TableHead>
              <TableHead className="hidden sm:table-cell">Última vez</TableHead>
              <TableHead className="hidden sm:table-cell">Status</TableHead>
              <TableHead className="text-right">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {devices.map((device) => {
              const blocked = blockedMacs.has(device.mac);
              const status = (
                <Badge variant={blocked ? "destructive" : device.connected ? "success" : "outline"}>
                  {blocked ? "bloqueado" : device.connected ? "conectado agora" : "desconectado"}
                </Badge>
              );
              return (
                <TableRow
                  key={device.mac}
                  className="cursor-pointer"
                  onClick={() => navigate(`/hotspot/devices/${encodeURIComponent(device.mac)}`)}
                >
                  <TableCell className="max-w-[12rem] sm:max-w-[18rem]">
                    <p className="truncate font-medium">{deviceLabel(device)}</p>
                    <p className="font-mono text-xs text-muted-foreground xl:hidden">{device.mac}</p>
                    <div className="mt-1 sm:hidden">{status}</div>
                  </TableCell>
                  <TableCell className="hidden whitespace-nowrap font-mono text-xs xl:table-cell">{device.mac}</TableCell>
                  <TableCell className="hidden 2xl:table-cell">
                    {device.firstSeenAt ? new Date(device.firstSeenAt).toLocaleString() : "—"}
                  </TableCell>
                  <TableCell className="hidden sm:table-cell">
                    {device.lastSeenAt ? new Date(device.lastSeenAt).toLocaleString() : "—"}
                  </TableCell>
                  <TableCell className="hidden sm:table-cell">{status}</TableCell>
                  <TableCell onClick={(e) => e.stopPropagation()}>
                    <div className="flex justify-end gap-1.5">
                      {device.connected && (
                        <Button variant="outline" size="sm" aria-label="Identificar" title="Identificar" onClick={() => setIdentifyMac(device.mac)}>
                          <ScanSearch className="h-4 w-4" />
                          <span className="sr-only">Identificar</span>
                        </Button>
                      )}
                      <HotspotDeviceBlockActions
                        compact
                        mac={device.mac}
                        blocked={blocked}
                        blockPendingMac={blockPendingMac}
                        unblockPendingMac={unblockPendingMac}
                        onBlock={onBlock}
                        onUnblock={onUnblock}
                      />
                    </div>
                  </TableCell>
                </TableRow>
              );
            })}
            {devices.length === 0 && (
              <TableRow>
                <TableCell colSpan={6} className="py-8 text-center text-muted-foreground">
                  Nenhum dispositivo visto ainda.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </CardContent>
      <DeviceIdentifyModal
        client={identifyDevice}
        open={identifyMac !== null}
        onOpenChange={(open) => !open && setIdentifyMac(null)}
      />
    </Card>
  );
}
