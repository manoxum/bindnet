import { RefreshCw, Square } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { countryFlag } from "@/lib/countries";
import { api } from "@/lib/api";
import { useVpnAction } from "@/components/vpn/useVpn";
import { describePolicy, type VpnOverview, type VpnWorker } from "@/components/vpn/vpn-types";

function uptime(seconds: number) {
  if (!seconds) return "—";
  const minutes = Math.floor(seconds / 60);
  return minutes < 60 ? `${minutes} min` : `${Math.floor(minutes / 60)} h ${minutes % 60} min`;
}

export function VpnTunnelsCard({ overview }: { overview?: VpnOverview }) {
  const workers: VpnWorker[] = overview?.status.workers ?? [];
  const manage = useVpnAction(
    ({ worker, action }: { worker: VpnWorker; action: "rotate" | "stop" }) =>
      api.post(`/vpn/workers/${encodeURIComponent(worker.id)}/${action}`, { generation: worker.generation }),
    "Pedido enviado ao túnel.",
  );
  return (
    <Card>
      <CardHeader>
        <CardTitle>Túneis</CardTitle>
        <CardDescription>
          Até {overview?.status.maxWorkers ?? "—"} saídas VPN em simultâneo, uma por política diferente. Só serve
          depois de provar um IP público diferente do direto.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Política</TableHead>
              <TableHead>Estado</TableHead>
              <TableHead className="hidden sm:table-cell">IP de saída</TableHead>
              <TableHead className="hidden md:table-cell">Ligado há</TableHead>
              <TableHead className="text-right">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {workers.length === 0 && (
              <TableRow>
                <TableCell colSpan={5} className="py-8 text-center text-sm text-muted-foreground">
                  Nenhum túnel ativo. Eles abrem quando um dispositivo ou a política padrão os pede.
                </TableCell>
              </TableRow>
            )}
            {workers.map((worker) => (
              <TableRow key={worker.id}>
                <TableCell>
                  <div className="font-medium">{describePolicy(worker.policy)}</div>
                  <div className="text-xs text-muted-foreground">
                    tun{worker.slot} · {worker.active} em uso {worker.retiring && "· a terminar"}
                  </div>
                </TableCell>
                <TableCell>
                  {worker.ready ? (
                    <Badge variant="success">{worker.currentCountry ? `${countryFlag(worker.currentCountry)} ${worker.currentCountry}` : "Ligado"}</Badge>
                  ) : (
                    <Badge variant="secondary">{worker.error ? "Falhou" : "A ligar…"}</Badge>
                  )}
                </TableCell>
                <TableCell className="hidden font-mono text-xs sm:table-cell">{worker.exitIP || "—"}</TableCell>
                <TableCell className="hidden md:table-cell">{uptime(worker.uptimeSeconds)}</TableCell>
                <TableCell className="text-right">
                  <div className="flex justify-end gap-1">
                    <Button
                      size="sm"
                      variant="outline"
                      aria-label="Trocar de servidor"
                      disabled={!worker.generation || manage.isPending}
                      onClick={() => manage.mutate({ worker, action: "rotate" })}
                    >
                      <RefreshCw className="h-4 w-4" />
                      <span className="hidden lg:inline">Trocar</span>
                    </Button>
                    <Button
                      size="sm"
                      variant="outline"
                      aria-label="Parar túnel"
                      disabled={manage.isPending}
                      onClick={() => manage.mutate({ worker, action: "stop" })}
                    >
                      <Square className="h-4 w-4" />
                      <span className="hidden lg:inline">Parar</span>
                    </Button>
                  </div>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </CardContent>
    </Card>
  );
}
