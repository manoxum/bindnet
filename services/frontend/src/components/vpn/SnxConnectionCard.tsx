import { useState, type FormEvent } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api } from "@/lib/api";
import { useSnxAction, type SnxStatus } from "@/components/vpn/useSnx";

const STATES: Record<SnxStatus["state"], [string, "success" | "warning" | "destructive" | "secondary" | "outline"]> = {
  unset: ["Por configurar", "outline"],
  off: ["Desligada", "secondary"],
  connecting: ["A ligar…", "warning"],
  waiting: ["A tentar de novo", "warning"],
  trust: ["Confirmar certificado", "warning"],
  failed: ["Falhou", "destructive"],
  connected: ["Ligada", "success"],
};

// Gateway e credenciais, ligar/desligar e o estado da ligação.
export function SnxConnectionCard({ status }: { status: SnxStatus }) {
  const [editing, setEditing] = useState(false);
  const connect = useSnxAction(() => api.post("/vpn/snx/connect"), "A ligar.");
  const disconnect = useSnxAction(() => api.post("/vpn/snx/disconnect"), "Ligação desligada.");
  const trust = useSnxAction((fingerprint: string) => api.post("/vpn/snx/trust", { fingerprint }), "Certificado confirmado.");
  const remove = useSnxAction(() => api.del("/vpn/snx/connection"), "Ligação removida.");
  const [label, variant] = STATES[status.state];
  const on = ["connecting", "waiting", "trust", "connected"].includes(status.state);
  const { officeIp, dns, suffix, timeout } = status.session;
  const facts = [
    ["Gateway", status.server],
    ["Utilizador", status.username],
    ["IP atribuído", officeIp],
    ["DNS internos", dns?.join(", ")],
    ["Domínio", suffix],
    ["Sessão expira", timeout],
    ["Redes internas", status.networks.join(", ")],
    ["Redes ignoradas", status.skipped?.join(", ")],
  ].filter(([, value]) => value);

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex flex-wrap items-center gap-2">
          Ligação à rede interna <Badge variant={variant}>{label}</Badge>
        </CardTitle>
        <CardDescription>
          Gateway Check Point (SNX). Só as redes que ele anunciar passam por aqui; o resto da internet não muda.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        {status.error && <p role="alert" className="text-sm text-destructive">{status.error}</p>}
        {status.state === "trust" && status.fingerprint && (
          <div className="space-y-2 rounded-lg border p-3 text-sm">
            <p>Primeira ligação a este gateway. Compare a impressão digital do certificado com a que o administrador da rede lhe deu.</p>
            <p className="break-all font-mono text-xs">{status.fingerprint}</p>
            <Button size="sm" disabled={trust.isPending} onClick={() => trust.mutate(status.fingerprint!)}>É a mesma, confiar</Button>
          </div>
        )}
        {facts.length > 0 && (
          <dl className="grid gap-x-6 gap-y-2 text-sm sm:grid-cols-2">
            {facts.map(([name, value]) => (
              <div key={name}>
                <dt className="text-muted-foreground">{name}</dt>
                <dd className="break-words">{value}</dd>
              </div>
            ))}
          </dl>
        )}
        {status.state !== "unset" && !editing && (
          <div className="flex flex-wrap gap-2">
            {on ? (
              <Button variant="outline" disabled={disconnect.isPending} onClick={() => disconnect.mutate()}>Desligar</Button>
            ) : (
              <Button disabled={connect.isPending} onClick={() => connect.mutate()}>Ligar</Button>
            )}
            <Button variant="outline" onClick={() => setEditing(true)}>Alterar dados</Button>
            <Button variant="ghost" disabled={remove.isPending} onClick={() => window.confirm("Apagar o gateway e as credenciais guardadas?") && remove.mutate()}>Remover</Button>
          </div>
        )}
        {(status.state === "unset" || editing) && (
          <SnxForm status={status} onDone={() => setEditing(false)} />
        )}
      </CardContent>
    </Card>
  );
}

function SnxForm({ status, onDone }: { status: SnxStatus; onDone: () => void }) {
  const [form, setForm] = useState({ server: status.server ?? "", username: status.username ?? "", password: "" });
  const save = useSnxAction(() => api.put("/vpn/snx/connection", form), "Dados guardados.");
  const submit = (event: FormEvent) => {
    event.preventDefault();
    save.mutate(undefined, { onSuccess: onDone });
  };
  const field = (name: keyof typeof form, label: string, extra: React.ComponentProps<typeof Input>) => (
    <div className="space-y-1.5">
      <Label htmlFor={`snx-${name}`}>{label}</Label>
      <Input id={`snx-${name}`} value={form[name]} onChange={(e) => setForm({ ...form, [name]: e.target.value })} {...extra} />
    </div>
  );
  return (
    <form onSubmit={submit} className="space-y-3 sm:max-w-sm">
      {field("server", "Gateway (endereço)", { required: true, placeholder: "vpn.empresa.pt" })}
      {field("username", "Utilizador", { required: true, autoComplete: "off" })}
      {field("password", "Palavra-passe", {
        type: "password",
        autoComplete: "new-password",
        required: status.state === "unset",
        placeholder: status.state === "unset" ? "" : "Vazio mantém a atual (só no mesmo gateway)",
      })}
      <div className="flex gap-2">
        <Button type="submit" disabled={save.isPending}>Guardar</Button>
        {status.state !== "unset" && <Button type="button" variant="outline" onClick={onDone}>Cancelar</Button>}
      </div>
    </form>
  );
}
