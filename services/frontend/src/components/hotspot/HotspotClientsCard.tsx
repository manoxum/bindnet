import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { ScanSearch } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { formatSpeedNow } from "@/components/hotspot/hotspot-limits-types";
import { useClientsStats } from "@/components/hotspot/useHotspotQueries";
import { DeviceIdentifyModal } from "@/components/hotspot/DeviceIdentifyModal";
import { WifiSignalIndicator } from "@/components/hotspot/WifiSignalIndicator";
import { HotspotDeviceBlockActions } from "@/components/hotspot/HotspotDeviceBlockActions";
import type { HotspotBlockMode } from "@/components/hotspot/useHotspotMutations";

// "manual" (bloqueio explicito do admin, modo "deauth" - desconectado
// do Wi-Fi), "manual_traffic" (bloqueio explicito, modo "traffic" - so
// trafego cortado, dispositivo continua associado), "credit" (credito
// esgotado) ou "quota" (cota de dados esgotada) - ver deviceBlockReason
// em services/backend/hotspot_device_block_reason.go. "" ou ausente =
// nao bloqueado.
export type HotspotBlockReason = "manual" | "manual_traffic" | "credit" | "quota" | "";

export interface HotspotClient {
  mac: string;
  ip: string;
  hostname: string;
  vendor?: string;
  deviceName?: string;
  osName?: string;
  confidence?: number;
  alias?: string;
  blocked?: boolean;
  blockReason?: HotspotBlockReason;
  profileId?: string;
  profileName?: string;
  signalDbm?: number;
}

// Rotulo compartilhado pela lista, resumo e cabecalho do dispositivo.
// Bloqueio prevalece sobre online/offline, seguindo a prioridade do backend.
export function blockStatusLabel(
  client: Pick<HotspotClient, "blocked" | "blockReason">,
  online = true,
): {
  label: string;
  variant: "success" | "destructive" | "outline";
} {
  switch (client.blockReason) {
    case "credit":
      return { label: "Sem crédito", variant: "destructive" };
    case "quota":
      return { label: "Cota esgotada", variant: "destructive" };
    case "manual_traffic":
      return { label: "Tráfego cortado", variant: "outline" };
    default:
      if (client.blocked) return { label: "Bloqueado", variant: "destructive" };
  }
  return online ? { label: "Online", variant: "success" } : { label: "Offline", variant: "outline" };
}

interface HotspotClientsCardProps {
  clients: HotspotClient[];
  running: boolean;
  blockPendingMac?: string;
  unblockPendingMac?: string;
  onBlock: (mac: string, mode: HotspotBlockMode) => void;
  onUnblock: (mac: string) => void;
}

export function HotspotClientsCard({
  clients,
  running,
  blockPendingMac,
  unblockPendingMac,
  onBlock,
  onUnblock,
}: HotspotClientsCardProps) {
  const navigate = useNavigate();
  const stats = useClientsStats(running);
  const statsByMac = new Map(stats.data?.map((entry) => [entry.mac, entry]));
  const [identifyMac, setIdentifyMac] = useState<string | null>(null);
  const identifyClient = clients.find((client) => client.mac === identifyMac);

  return (
    <Card>
      <CardHeader>
        <CardTitle>Clientes conectados ({clients.length})</CardTitle>
      </CardHeader>
      <CardContent>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Identificação</TableHead>
              <TableHead className="hidden 2xl:table-cell">Endereço</TableHead>
              <TableHead className="hidden 2xl:table-cell">MAC</TableHead>
              <TableHead className="hidden lg:table-cell">Perfil</TableHead>
              <TableHead className="hidden xl:table-cell">Sinal</TableHead>
              <TableHead className="hidden xl:table-cell">Velocidade</TableHead>
              <TableHead className="hidden sm:table-cell">Status</TableHead>
              <TableHead className="text-right">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {clients.map((client) => {
              const clientStats = statsByMac.get(client.mac);
              return (
              <TableRow
                key={client.mac}
                className="cursor-pointer"
                onClick={() => navigate(`/hotspot/devices/${encodeURIComponent(client.mac)}`)}
              >
                <TableCell>
                  {client.alias || client.deviceName || client.vendor || client.osName ? (
                    <div className="max-w-[11rem] sm:max-w-[16rem]">
                      <p className="truncate font-medium">{client.alias || client.deviceName || client.vendor}</p>
                      <p className="truncate text-xs text-muted-foreground">
                        {[client.vendor, client.osName, client.confidence ? `${client.confidence}%` : ""]
                          .filter(Boolean)
                          .join(" · ")}
                      </p>
                    </div>
                  ) : (
                    <span className="text-sm text-muted-foreground">Sem identificação</span>
                  )}
                  {/* Nos ecrãs estreitos o endereço e o MAC descem para aqui. */}
                  <p className="font-mono text-xs text-muted-foreground 2xl:hidden">{client.ip}</p>
                  <p className="font-mono text-xs text-muted-foreground 2xl:hidden">{client.mac}</p>
                  <Badge variant={blockStatusLabel(client).variant} className="mt-1 sm:hidden">{blockStatusLabel(client).label}</Badge>
                </TableCell>
                <TableCell className="hidden 2xl:table-cell">
                  <p>{client.ip}</p>
                  <p className="max-w-[12rem] truncate text-xs text-muted-foreground">{client.hostname || "sem hostname"}</p>
                </TableCell>
                <TableCell className="hidden whitespace-nowrap font-mono text-xs 2xl:table-cell">{client.mac}</TableCell>
                <TableCell className="hidden lg:table-cell">
                  <span>{client.profileName || "Padrão"}</span>
                </TableCell>
                <TableCell className="hidden xl:table-cell">
                  <WifiSignalIndicator dbm={client.signalDbm} />
                </TableCell>
                <TableCell className="hidden xl:table-cell">
                  <div className="flex flex-col gap-0.5 whitespace-nowrap text-xs text-muted-foreground">
                    <span className="flex items-center gap-1">
                      <span className="h-1.5 w-1.5 rounded-full bg-primary" />
                      {formatSpeedNow(clientStats?.downloadBps ?? 0, "bit")}
                    </span>
                    <span className="flex items-center gap-1">
                      <span className="h-1.5 w-1.5 rounded-full bg-primary/40" />
                      {formatSpeedNow(clientStats?.uploadBps ?? 0, "bit")}
                    </span>
                  </div>
                </TableCell>
                <TableCell className="hidden sm:table-cell">
                  {(() => {
                    const status = blockStatusLabel(client);
                    return <Badge variant={status.variant}>{status.label}</Badge>;
                  })()}
                </TableCell>
                <TableCell onClick={(e) => e.stopPropagation()}>
                  <div className="flex justify-end gap-1.5">
                    <Button
                      variant="outline"
                      size="sm"
                      aria-label="Identificar"
                      title="Identificar"
                      onClick={() => setIdentifyMac(client.mac)}
                    >
                      <ScanSearch className="h-4 w-4" />
                      <span className="sr-only">Identificar</span>
                    </Button>
                    <HotspotDeviceBlockActions
                      compact
                      mac={client.mac}
                      blocked={!!client.blocked}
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
            {running && clients.length === 0 && (
              <TableRow>
                <TableCell colSpan={8} className="py-8 text-center text-muted-foreground">
                  Nenhum cliente conectado.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </CardContent>
      <DeviceIdentifyModal
        client={identifyClient}
        open={identifyMac !== null}
        onOpenChange={(open) => !open && setIdentifyMac(null)}
      />
    </Card>
  );
}

/** Nome legível de um cliente do hotspot. */
export function clientLabel(client: HotspotClient) {
  return client.alias || client.hostname || client.vendor || client.mac;
}
