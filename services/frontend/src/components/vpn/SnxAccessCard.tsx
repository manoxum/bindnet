import { useQuery } from "@tanstack/react-query";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Switch } from "@/components/ui/switch";
import { clientLabel, type HotspotClient } from "@/components/hotspot/HotspotClientsCard";
import { api } from "@/lib/api";
import { useSnxAction, type SnxAccess } from "@/components/vpn/useSnx";

// Quem chega à rede interna: este computador e os dispositivos do hotspot escolhidos.
export function SnxAccessCard({ access }: { access: SnxAccess }) {
  const clients = useQuery<HotspotClient[]>({
    queryKey: ["hotspot", "clients"],
    queryFn: () => api.get<HotspotClient[]>("/hotspot/clients"),
    refetchInterval: 15_000,
    retry: false,
  });
  const save = useSnxAction((value: SnxAccess) => api.put("/vpn/snx/access", value), "Acesso guardado.");
  const known = clients.data ?? [];
  // Quem tem acesso mas não está ligado continua na lista, para se poder tirar.
  const macs = [...new Set([...known.map((c) => c.mac), ...access.macs])];
  const label = (mac: string) => {
    const client = known.find((c) => c.mac === mac);
    return client ? clientLabel(client) : mac;
  };
  const row = (key: string, title: string, detail: string, checked: boolean, change: (on: boolean) => SnxAccess) => (
    <li key={key} className="flex items-center justify-between gap-3 py-2">
      <div className="min-w-0">
        <div className="truncate text-sm font-medium">{title}</div>
        <div className="truncate text-xs text-muted-foreground">{detail}</div>
      </div>
      <Switch checked={checked} disabled={save.isPending} aria-label={`Acesso de ${title}`} onCheckedChange={(on) => save.mutate(change(on))} />
    </li>
  );

  return (
    <Card>
      <CardHeader>
        <CardTitle>Quem tem acesso</CardTitle>
        <CardDescription>Ninguém tem acesso até ser escolhido aqui. Dispositivos bloqueados no hotspot não passam.</CardDescription>
      </CardHeader>
      <CardContent>
        <ul className="divide-y">
          {row("host", "Este computador", "Programas abertos nesta máquina", access.host, (host) => ({ ...access, host }))}
          {macs.map((mac) =>
            row(mac, label(mac), mac, access.macs.includes(mac), (on) => ({
              ...access,
              macs: on ? [...access.macs, mac] : access.macs.filter((m) => m !== mac),
            })),
          )}
        </ul>
      </CardContent>
    </Card>
  );
}
