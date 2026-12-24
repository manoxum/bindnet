import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { countryFlag } from "@/lib/countries";
import { api } from "@/lib/api";
import { clientLabel, type HotspotClient } from "@/components/hotspot/HotspotClientsCard";
import { useVpnAction, useVpnDevices, VPN_KEYS } from "@/components/vpn/useVpn";
import type { VpnProfile, VpnServer } from "@/components/vpn/vpn-types";

// Usa um servidor já descoberto diretamente da lista: no padrão do hotspot, em
// dispositivos concretos, ou em todos (padrão + remove as políticas próprias).
// Serve também para um perfil .ovpn importado (`profile`).
export function UseServerDialog({ server, profile, onClose }: { server?: VpnServer; profile?: VpnProfile; onClose: () => void }) {
  const devices = useVpnDevices();
  const names = useQuery<HotspotClient[]>({
    queryKey: ["hotspot", "clients"],
    queryFn: () => api.get<HotspotClient[]>("/hotspot/clients"),
    retry: false,
  });
  const [all, setAll] = useState(false);
  const [hotspot, setHotspot] = useState(true);
  const [macs, setMacs] = useState<string[]>([]);
  const use = useVpnAction(
    () => api.post("/vpn/use", { ...(profile ? { profileId: profile.id } : { serverId: server?.id }), hotspot: hotspot || all, all, macs: all ? [] : macs }),
    profile ? "Perfil aplicado." : "Servidor aplicado.",
    [VPN_KEYS.devices, VPN_KEYS.settings],
  );
  const live = devices.data?.live ?? [];
  const label = (mac: string) => {
    const client = (names.data ?? []).find((c) => c.mac === mac);
    return client ? clientLabel(client) : mac;
  };
  const toggleMac = (mac: string) => setMacs((current) => (current.includes(mac) ? current.filter((m) => m !== mac) : [...current, mac]));
  const nothing = !all && !hotspot && macs.length === 0;

  return (
    <Dialog open onOpenChange={(open) => { if (!open && !use.isPending) onClose(); }}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{profile ? "Usar este perfil" : "Usar este servidor"}</DialogTitle>
          <DialogDescription>
            {profile
              ? `${countryFlag(profile.country)} ${profile.name}`
              : `${countryFlag(server?.country)} ${server?.country || "??"} · ${server?.ip} (${server?.protocol}/${server?.port})`}. Escolha onde a saída por {profile ? "este perfil" : "este servidor"} passa a valer.
            A VPN do hotspot é ligada se estiver desligada.
          </DialogDescription>
        </DialogHeader>
        <div className="space-y-4 text-sm">
          <label className="flex items-start gap-2">
            <input type="checkbox" className="mt-1" checked={all} onChange={(e) => setAll(e.target.checked)} />
            <span>
              <span className="font-medium">Todos</span>
              <span className="block text-muted-foreground">Hotspot (padrão) e todos os dispositivos: apaga as políticas próprias de cada um.</span>
            </span>
          </label>
          <label className="flex items-start gap-2">
            <input type="checkbox" className="mt-1" checked={hotspot || all} disabled={all} onChange={(e) => setHotspot(e.target.checked)} />
            <span>
              <span className="font-medium">Hotspot (padrão)</span>
              <span className="block text-muted-foreground">Todos os dispositivos que não têm uma política própria.</span>
            </span>
          </label>
          <div className="space-y-2">
            <div className="font-medium">Dispositivos específicos</div>
            {live.length === 0 && <p className="text-muted-foreground">Nenhum dispositivo ligado ao hotspot agora.</p>}
            <div className="max-h-48 space-y-1 overflow-y-auto">
              {live.map((state) => (
                <label key={state.mac} className="flex items-center gap-2">
                  <input type="checkbox" checked={all || macs.includes(state.mac)} disabled={all} onChange={() => toggleMac(state.mac)} />
                  <span>{label(state.mac)}</span>
                  <span className="font-mono text-xs text-muted-foreground">{state.ip}</span>
                </label>
              ))}
            </div>
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" disabled={use.isPending} onClick={onClose}>Cancelar</Button>
          <Button disabled={nothing || use.isPending} onClick={() => use.mutate(undefined, { onSuccess: onClose })}>Usar</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
