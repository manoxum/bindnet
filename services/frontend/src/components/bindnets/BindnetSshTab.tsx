import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Check, Copy, KeyRound, ShieldAlert, ShieldCheck, Terminal, X } from "lucide-react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { SelectNative } from "@/components/ui/select-native";
import { Switch } from "@/components/ui/switch";
import { api, ApiError } from "@/lib/api";
import type { Pairing } from "@/lib/pairing";

interface SshPeer {
  pairingId: string;
  peerName: string;
  offer: boolean;
  trusted: boolean;
  target: string;
  forwardPort: number;
  listening: boolean;
  username: string;
  hostUser: string;
  startDir: string;
  hasPassword: boolean;
}
interface SshRequest {
  id: number;
  pairingId: string;
  peerName: string;
  state: string;
  decidedBy: string;
  createdAt: string;
}
interface HostUser {
  name: string;
  uid: number;
  home: string;
  shell: string;
}
interface SshOverview {
  peers: SshPeer[];
  requests: SshRequest[];
  gatewayKey: string;
}

const STATE_LABEL: Record<string, string> = { pending: "À espera", approved: "Aprovado", denied: "Negado", expired: "Expirou", closed: "Terminou", failed: "Falhou" };

async function copy(text: string, what: string) {
  await navigator.clipboard.writeText(text);
  toast.success(`${what} copiado.`);
}

// SSH deste nó: o que oferecemos (conta dedicada + mapeamento ao utilizador do
// host + aprovação) e a porta local para o SSH dele.
export function BindnetSshTab({ pairing }: { pairing: Pairing }) {
  const queryClient = useQueryClient();
  const overview = useQuery<SshOverview>({ queryKey: ["mesh-ssh"], queryFn: () => api.get("/mesh/ssh"), refetchInterval: 3_000 });
  const hostUsers = useQuery<{ available: boolean; users: HostUser[] }>({ queryKey: ["mesh-ssh-host-users"], queryFn: () => api.get("/mesh/ssh/host-users"), staleTime: 60_000 });
  const peer = overview.data?.peers.find((item) => item.pairingId === pairing.id);
  const requests = (overview.data?.requests ?? []).filter((item) => item.pairingId === pairing.id);
  const [form, setForm] = useState({ offer: false, trusted: false, hostUser: "", startDir: "", username: "", target: "10.91.0.1:22" });
  const [port, setPort] = useState("");
  const [password, setPassword] = useState<string | null>(null);
  const [loaded, setLoaded] = useState(false);

  useEffect(() => {
    if (!peer || loaded) return;
    setForm({ offer: peer.offer, trusted: peer.trusted, hostUser: peer.hostUser, startDir: peer.startDir, username: peer.username, target: peer.target });
    setPort(peer.forwardPort > 0 ? String(peer.forwardPort) : "");
    setLoaded(true);
  }, [peer, loaded]);

  const save = useMutation({
    mutationFn: (input: { newPassword?: boolean; forwardPort?: number }) =>
      api.put<{ peer: SshPeer; password: string }>(`/mesh/pairings/${pairing.id}/ssh`, {
        ...form,
        forwardPort: input.forwardPort ?? peer?.forwardPort ?? 0,
        newPassword: input.newPassword ?? false,
      }),
    onSuccess: (result) => {
      if (result.password) setPassword(result.password);
      else toast.success("SSH atualizado.");
      queryClient.invalidateQueries({ queryKey: ["mesh-ssh"] });
    },
    onError: (error) => toast.error(error instanceof ApiError ? error.message : "Falha ao guardar o SSH"),
  });
  const decide = useMutation({
    mutationFn: ({ id, approve }: { id: number; approve: boolean }) => api.post(`/mesh/ssh/requests/${id}/decision`, { approve }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["mesh-ssh"] }),
    onError: (error) => toast.error(error instanceof ApiError ? error.message : "Falha ao responder"),
  });

  const pending = requests.filter((item) => item.state === "pending");
  const portNumber = Number(port);
  const connectUser = "<utilizador>";

  return (
    <div className="space-y-4">
      {pending.map((item) => (
        <div key={item.id} className="flex flex-col gap-3 rounded-lg border border-warning/40 bg-warning/5 p-4 sm:flex-row sm:items-center">
          <ShieldAlert className="h-5 w-5 shrink-0 text-warning" />
          <div className="min-w-0 flex-1">
            <p className="break-words text-sm font-medium">{item.peerName} quer abrir uma sessão SSH neste computador</p>
            <p className="text-xs text-muted-foreground">Entra como {peer?.hostUser || "o utilizador mapeado"}. Sem resposta em 60 s, o pedido é negado.</p>
          </div>
          <div className="flex shrink-0 gap-2 [&>button]:flex-1">
            <Button size="sm" variant="outline" onClick={() => decide.mutate({ id: item.id, approve: false })} disabled={decide.isPending}>
              <X className="h-4 w-4" />
              Negar
            </Button>
            <Button size="sm" onClick={() => decide.mutate({ id: item.id, approve: true })} disabled={decide.isPending}>
              <Check className="h-4 w-4" />
              Aprovar
            </Button>
          </div>
        </div>
      ))}

      <Card>
        <CardHeader>
          <CardTitle className="flex min-w-0 gap-2 break-words [&>svg]:mt-0.5 [&>svg]:shrink-0">
            <ShieldCheck className="h-4 w-4" />
            Oferecer o SSH deste computador a {pairing.peerName}
          </CardTitle>
          <CardDescription>
            O nó entra no gateway SSH do Bindnet com um utilizador e uma senha dedicados; o Bindnet abre a sessão no host como o utilizador mapeado, por isso os
            privilégios são os desse utilizador (nunca root).
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex items-center justify-between gap-3 rounded-lg border p-3">
            <div>
              <Label htmlFor="ssh-offer">Oferecer SSH</Label>
              <p className="text-xs text-muted-foreground">Desligar apaga a senha deste nó.</p>
            </div>
            <Switch id="ssh-offer" checked={form.offer} onCheckedChange={(offer) => setForm({ ...form, offer, trusted: offer && form.trusted })} />
          </div>
          {form.offer && (
            <>
              <div className="grid gap-3 sm:grid-cols-2">
                <div className="space-y-1.5">
                  <Label htmlFor="ssh-user">Utilizador dedicado do nó</Label>
                  <Input id="ssh-user" value={form.username} placeholder={`bn-${pairing.peerName.toLowerCase().replace(/[^a-z0-9]+/g, "-")}`} onChange={(event) => setForm({ ...form, username: event.target.value })} />
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="ssh-host-user">Utilizador do host equivalente</Label>
                  {hostUsers.data?.available ? (
                    <SelectNative id="ssh-host-user" value={form.hostUser} onChange={(event) => setForm({ ...form, hostUser: event.target.value })}>
                      <option value="">Escolha um utilizador…</option>
                      {/* Um utilizador guardado que já não existe no host continua visível, para se poder trocar. */}
                      {form.hostUser && !hostUsers.data.users.some((user) => user.name === form.hostUser) && <option value={form.hostUser}>{form.hostUser} (não existe no host)</option>}
                      {hostUsers.data.users.map((user) => (
                        <option key={user.name} value={user.name}>
                          {user.name} — {user.home}
                        </option>
                      ))}
                    </SelectNative>
                  ) : (
                    <Input id="ssh-host-user" value={form.hostUser} placeholder="ex.: deploy" onChange={(event) => setForm({ ...form, hostUser: event.target.value })} />
                  )}
                  {hostUsers.data && !hostUsers.data.available && <p className="text-xs text-muted-foreground">Lista do host indisponível (monte /etc/passwd no backend); escreva o nome.</p>}
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="ssh-dir">Pasta inicial (opcional)</Label>
                  <Input id="ssh-dir" value={form.startDir} placeholder={hostUsers.data?.users.find((user) => user.name === form.hostUser)?.home ?? "/srv/app (vazio = pasta pessoal)"} onChange={(event) => setForm({ ...form, startDir: event.target.value })} />
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="ssh-target">sshd do host</Label>
                  <Input id="ssh-target" value={form.target} onChange={(event) => setForm({ ...form, target: event.target.value })} />
                </div>
              </div>
              <div className="flex items-center justify-between gap-3 rounded-lg border p-3">
                <div className="min-w-0">
                  <Label htmlFor="ssh-trusted">Nó de confiança</Label>
                  <p className="text-xs text-muted-foreground">Sem isto, cada ligação pede a sua aprovação aqui (60 s). Com isto, passa direto, só com utilizador e senha.</p>
                </div>
                <Switch id="ssh-trusted" checked={form.trusted} onCheckedChange={(trusted) => setForm({ ...form, trusted })} />
              </div>
            </>
          )}
          <div className="flex flex-wrap gap-2">
            <Button onClick={() => save.mutate({})} disabled={save.isPending}>
              Guardar
            </Button>
            {form.offer && peer?.offer && (
              <Button variant="outline" onClick={() => save.mutate({ newPassword: true })} disabled={save.isPending}>
                <KeyRound className="h-4 w-4" />
                Gerar nova senha
              </Button>
            )}
          </div>
          {password && (
            <div className="space-y-2 rounded-lg border border-primary/40 bg-primary/5 p-3">
              <p className="text-sm font-medium">Senha de {form.username || peer?.username} — mostrada só agora</p>
              <div className="flex items-center gap-2">
                <code className="min-w-0 flex-1 break-all rounded bg-muted px-2 py-1.5 text-sm">{password}</code>
                <Button size="sm" variant="outline" aria-label="Copiar senha" onClick={() => void copy(password, "Senha")}>
                  <Copy className="h-4 w-4" />
                </Button>
              </div>
              <p className="text-xs text-muted-foreground">O Bindnet guarda só o hash. Entregue-a ao dono do nó por um canal seguro.</p>
            </div>
          )}
          {form.offer && overview.data?.gatewayKey && (
            <details className="rounded-lg border p-3 text-sm">
              <summary className="cursor-pointer font-medium">Autorizar o gateway no utilizador do host (uma vez)</summary>
              <p className="mt-2 text-xs text-muted-foreground [&_code]:break-all">
                Acrescente esta linha a <code>~{form.hostUser || "utilizador"}/.ssh/authorized_keys</code>. Pode restringi-la com <code>from="10.91.0.0/16"</code> à frente.
              </p>
              <div className="mt-2 flex items-start gap-2">
                <code className="min-w-0 flex-1 break-all rounded bg-muted px-2 py-1.5 text-xs">{overview.data.gatewayKey}</code>
                <Button size="sm" variant="outline" aria-label="Copiar chave" onClick={() => void copy(overview.data!.gatewayKey, "Chave")}>
                  <Copy className="h-4 w-4" />
                </Button>
              </div>
            </details>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="flex min-w-0 gap-2 break-words [&>svg]:mt-0.5 [&>svg]:shrink-0">
            <Terminal className="h-4 w-4" />
            Aceder ao SSH de {pairing.peerName}
          </CardTitle>
          <CardDescription>Abre uma porta só neste computador (127.0.0.1) que liga ao gateway SSH dele pela malha. Use o utilizador e a senha que ele lhe deu.</CardDescription>
        </CardHeader>
        <CardContent className="space-y-3">
          <div className="flex flex-wrap items-end gap-2">
            <div className="space-y-1.5">
              <Label htmlFor="ssh-port">Porta local</Label>
              <Input id="ssh-port" className="w-32" inputMode="numeric" placeholder="2201" value={port} onChange={(event) => setPort(event.target.value.replace(/\D/g, ""))} />
            </div>
            <Button onClick={() => save.mutate({ forwardPort: portNumber })} disabled={save.isPending || !(portNumber >= 1024)}>
              {peer?.listening ? "Atualizar porta" : "Abrir porta"}
            </Button>
            {peer?.listening && (
              <Button variant="outline" onClick={() => { setPort(""); save.mutate({ forwardPort: 0 }); }} disabled={save.isPending}>
                Fechar
              </Button>
            )}
            {peer?.listening ? <Badge>a ouvir em 127.0.0.1:{peer.forwardPort}</Badge> : <Badge variant="outline">fechada</Badge>}
          </div>
          {peer?.listening && (
            <div className="flex items-center gap-2">
              <code className="min-w-0 flex-1 break-all rounded bg-muted px-2 py-1.5 text-sm">ssh -p {peer.forwardPort} {connectUser}@127.0.0.1</code>
              <Button size="sm" variant="outline" aria-label="Copiar comando" onClick={() => void copy(`ssh -p ${peer.forwardPort} ${connectUser}@127.0.0.1`, "Comando")}>
                <Copy className="h-4 w-4" />
              </Button>
            </div>
          )}
        </CardContent>
      </Card>

      {requests.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle>Pedidos recentes</CardTitle>
          </CardHeader>
          <CardContent className="divide-y">
            {requests.slice(0, 8).map((item) => (
              <div key={item.id} className="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 py-2 text-sm">
                <span className="text-muted-foreground">{new Date(item.createdAt).toLocaleString("pt-PT", { dateStyle: "short", timeStyle: "short" })}</span>
                <span className="flex items-center gap-2">
                  {item.decidedBy === "trusted" && <Badge variant="outline">nó de confiança</Badge>}
                  <Badge variant={item.state === "denied" || item.state === "failed" ? "destructive" : "secondary"}>{STATE_LABEL[item.state] ?? item.state}</Badge>
                </span>
              </div>
            ))}
          </CardContent>
        </Card>
      )}
    </div>
  );
}
