import { useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { ExternalLink } from "lucide-react";
import { api } from "@/lib/api";
import { countryCodeByName, countryFlag } from "@/lib/countries";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { JantitAccount } from "@/components/vpn/JantitAccount";
import type { JantitOption, JantitSession } from "@/components/vpn/jantit-types";

export function VpnJantitSource() {
  const [expanded, setExpanded] = useState(false);
  const [location, setLocation] = useState("");
  const [server, setServer] = useState("");
  const [accepted, setAccepted] = useState(false);
  const [session, setSession] = useState<JantitSession>();
  const locations = useQuery({ queryKey: ["vpn", "jantit", "locations"], queryFn: () => api.get<JantitOption[]>("/vpn/jantit/locations"), enabled: expanded, retry: false, staleTime: 300_000 });
  const servers = useQuery({ queryKey: ["vpn", "jantit", "servers", location], queryFn: () => api.get<JantitOption[]>(`/vpn/jantit/servers/${encodeURIComponent(location)}`), enabled: expanded && !!location, retry: false, staleTime: 300_000 });
  const create = useMutation({
    mutationFn: () => api.post<JantitSession>("/vpn/jantit/sessions", { server, country: countryCodeByName(locations.data?.find((item) => item.id === location)?.name) }),
    onSuccess: setSession,
  });
  return (
    <div className="space-y-4 rounded-lg border border-dashed p-4 text-sm">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex flex-wrap items-center gap-2"><span className="font-medium">VPN Jantit</span><Badge variant="secondary">Criação assistida</Badge></div>
        {!expanded && <Button variant="outline" onClick={() => setExpanded(true)}>Adicionar conta</Button>}
      </div>
      <p className="text-muted-foreground">
        Crie a conta, descarregue o perfil e integre-o no Bindnet neste fluxo. O hCaptcha tenta validar automaticamente;
        se exigir um desafio, resolva-o para continuar. Sem serviço de resolução pago.
      </p>
      {expanded && (session ? <JantitAccount session={session} onDone={() => { setSession(undefined); create.reset(); }} /> : (
        <form className="space-y-4" onSubmit={(e) => { e.preventDefault(); create.mutate(); }}>
          <div className="grid gap-3 sm:grid-cols-2">
            <div className="space-y-1">
              <Label htmlFor="jantit-location">Localização</Label>
              <select id="jantit-location" required className="flex h-10 w-full rounded-md border border-input bg-background px-3" value={location} onChange={(e) => { setLocation(e.target.value); setServer(""); }}>
                <option value="">{locations.isFetching ? "A procurar localizações…" : "Escolha a localização"}</option>
                {locations.data?.map((item) => <option key={item.id} value={item.id}>{countryFlag(countryCodeByName(item.name))} {item.name}</option>)}
              </select>
            </div>
            <div className="space-y-1">
              <Label htmlFor="jantit-server">Servidor</Label>
              <select id="jantit-server" required disabled={!location} className="flex h-10 w-full rounded-md border border-input bg-background px-3 disabled:opacity-50" value={server} onChange={(e) => setServer(e.target.value)}>
                <option value="">{servers.isFetching ? "A procurar servidores…" : "Escolha o servidor"}</option>
                {servers.data?.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
              </select>
              {location && servers.data?.length === 0 && <p className="text-muted-foreground">Sem servidores gratuitos disponíveis nesta localização.</p>}
            </div>
          </div>
          <label className="flex items-start gap-2">
            <input type="checkbox" required checked={accepted} onChange={(e) => setAccepted(e.target.checked)} className="mt-1" />
            <span>Aceito os <a className="text-primary underline" href="https://www.vpnjantit.com/terms-and-service" target="_blank" rel="noreferrer">termos do VPN Jantit</a> e autorizo criar uma conta no servidor escolhido.</span>
          </label>
          {(locations.error || servers.error || create.error) && <p role="alert" className="text-destructive">{(locations.error || servers.error || create.error)?.message}</p>}
          <Button type="submit" disabled={!server || !accepted || create.isPending}>{create.isPending ? "A preparar…" : "Criar conta e integrar"}</Button>
        </form>
      ))}
      <a href="https://www.vpnjantit.com/free-openvpn" target="_blank" rel="noreferrer noopener" className="inline-flex items-center gap-1 text-primary hover:underline">
        Abrir o VPN Jantit <ExternalLink className="h-3.5 w-3.5" />
      </a>
    </div>
  );
}
