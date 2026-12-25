import { useEffect, useState } from "react";
import { AlertTriangle } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { api } from "@/lib/api";
import { PolicyFields } from "@/components/vpn/PolicyFields";
import { useVpnAction, useVpnSettings, VPN_KEYS } from "@/components/vpn/useVpn";
import type { VpnOverview, VpnSettings } from "@/components/vpn/vpn-types";

// Interruptor geral + política padrão do hotspot. Cada dispositivo pode ter a sua
// própria (cartão «Dispositivos»). Aplica-se em até 15 s, no ciclo do hotspot.
export function VpnHotspotCard({ overview }: { overview?: VpnOverview }) {
  const settings = useVpnSettings();
  const [form, setForm] = useState<VpnSettings | null>(null);
  useEffect(() => {
    if (settings.data) setForm(settings.data);
  }, [settings.data]);
  const save = useVpnAction(
    (value: VpnSettings) => api.put("/vpn/settings", value),
    "Configuração guardada. Aplica-se em até 15 s.",
    [VPN_KEYS.settings, VPN_KEYS.devices],
  );
  if (!form) {
    if (settings.isError) return <p role="alert" className="text-sm text-destructive">Não foi possível carregar esta configuração.</p>;
    return <div className="h-64 animate-pulse rounded-lg border bg-muted/30" />;
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>VPN no hotspot</CardTitle>
        <CardDescription>
          Com a VPN ligada, o tráfego dos dispositivos escolhidos sai por um túnel OpenVPN. Se o túnel cair, o
          dispositivo fica sem internet — nunca volta à saída direta.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        <label className="flex items-center gap-3 text-sm font-medium">
          <Switch checked={form.enabled} aria-label="Ligar a VPN no hotspot" onCheckedChange={(enabled) => setForm({ ...form, enabled })} />
          VPN ligada
        </label>
        <div className="space-y-1.5 sm:max-w-2xl">
          <Label>Política padrão (dispositivos sem política própria)</Label>
          <PolicyFields value={form.defaultPolicy} overview={overview} onChange={(defaultPolicy) => setForm({ ...form, defaultPolicy })} />
        </div>
        <div className="space-y-1.5 sm:max-w-xs">
          <Label htmlFor="vpn-dns">DNS usado dentro do túnel</Label>
          <Input id="vpn-dns" inputMode="decimal" value={form.dns} onChange={(e) => setForm({ ...form, dns: e.target.value })} />
        </div>
        <p className="flex max-w-4xl gap-2 text-xs leading-relaxed text-muted-foreground">
          <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-warning" />
          Os dispositivos com VPN resolvem nomes por este DNS público, pelo túnel: perdem os domínios locais, o
          split-horizon e os filtros de conteúdo do Bindnet. Limites de velocidade e contagem de dados do hotspot não
          se aplicam ao tráfego da VPN, e dispositivos bloqueados nunca usam VPN. Um dispositivo que acabou de ligar
          pode sair direto até 15 s, até ao primeiro ciclo.
        </p>
      </CardContent>
      <CardFooter className="justify-end border-t py-4">
        <Button disabled={save.isPending} onClick={() => save.mutate(form)}>Guardar</Button>
      </CardFooter>
    </Card>
  );
}
