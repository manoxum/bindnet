import { useMemo, useState } from "react";
import { Power, Trash2 } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { InventoryNameCell } from "@/components/inventory/InventoryNameCell";
import { useInventory } from "@/components/inventory/useInventory";
import { usePageHeader } from "@/hooks/usePageHeader";

function formatSeen(value: string) {
  return new Date(value).toLocaleString("pt-PT", { dateStyle: "short", timeStyle: "short" });
}

export function InventoryPage() {
  usePageHeader({
    title: "Inventário",
    description: "Dispositivos vistos na rede local (LAN e hotspot), com fabricante e Wake-on-LAN.",
  });
  const { devices, rename, wake, remove } = useInventory();
  const [filter, setFilter] = useState("");

  const rows = useMemo(() => {
    const term = filter.trim().toLowerCase();
    const list = devices.data ?? [];
    if (!term) return list;
    return list.filter((d) => [d.name, d.mac, d.vendor, d.lastIp].some((v) => v.toLowerCase().includes(term)));
  }, [devices.data, filter]);
  const online = (devices.data ?? []).filter((d) => d.online).length;

  return (
    <div className="space-y-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <p className="text-sm text-muted-foreground">
          {devices.data ? `${devices.data.length} dispositivo(s), ${online} ligado(s) agora.` : "A carregar…"} A lista
          vem da tabela ARP do servidor, lida a cada minuto.
        </p>
        <Input
          className="sm:w-64"
          placeholder="Procurar nome, MAC, IP, fabricante"
          value={filter}
          onChange={(e) => setFilter(e.target.value)}
        />
      </div>
      <Card>
        <CardContent className="p-0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Dispositivo</TableHead>
                <TableHead>Estado</TableHead>
                <TableHead className="hidden md:table-cell">Fabricante</TableHead>
                <TableHead className="hidden sm:table-cell">IP</TableHead>
                <TableHead className="hidden lg:table-cell">Visto por último</TableHead>
                <TableHead className="text-right">Ações</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {rows.map((device) => (
                <TableRow key={device.mac}>
                  <TableCell>
                    <InventoryNameCell
                      name={device.name}
                      fallback={device.vendor || "Sem nome"}
                      onSave={(name) => rename.mutate({ mac: device.mac, name })}
                    />
                    <span className="font-mono text-xs text-muted-foreground">{device.mac}</span>
                  </TableCell>
                  <TableCell>
                    <Badge variant={device.online ? "success" : "outline"}>{device.online ? "Ligado" : "Desligado"}</Badge>
                  </TableCell>
                  <TableCell className="hidden md:table-cell">{device.vendor || "—"}</TableCell>
                  <TableCell className="hidden sm:table-cell">
                    <span className="font-mono text-xs">{device.lastIp}</span>
                    <span className="block text-xs text-muted-foreground">{device.lastInterface}</span>
                  </TableCell>
                  <TableCell className="hidden lg:table-cell">{formatSeen(device.lastSeenAt)}</TableCell>
                  <TableCell className="text-right">
                    <div className="flex justify-end gap-1">
                      <Button size="sm" variant="outline" aria-label="Acordar (Wake-on-LAN)" onClick={() => wake.mutate(device.mac)}>
                        <Power className="h-4 w-4" />
                        <span className="hidden sm:inline">Acordar</span>
                      </Button>
                      <Button size="sm" variant="ghost" aria-label="Remover do inventário" onClick={() => remove.mutate(device.mac)}>
                        <Trash2 className="h-4 w-4" />
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))}
              {rows.length === 0 && (
                <TableRow>
                  <TableCell colSpan={6} className="py-8 text-center text-muted-foreground">
                    Nenhum dispositivo encontrado.
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  );
}
