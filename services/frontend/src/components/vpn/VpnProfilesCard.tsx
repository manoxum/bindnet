import { useState } from "react";
import { FlaskConical, Trash2, Upload } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { countryFlag } from "@/lib/countries";
import { api } from "@/lib/api";
import { useVpnAction, VPN_KEYS } from "@/components/vpn/useVpn";
import { UseServerDialog } from "@/components/vpn/UseServerDialog";
import type { VpnOverview, VpnProfile } from "@/components/vpn/vpn-types";

const EMPTY = { name: "", country: "", profile: "", username: "", password: "" };

export function VpnProfilesCard({ overview }: { overview?: VpnOverview }) {
  const [form, setForm] = useState(EMPTY);
  const [importing, setImporting] = useState(false);
  const [removing, setRemoving] = useState<VpnProfile | null>(null);
  const add = useVpnAction(
    () => api.post("/vpn/profiles", { ...form, country: form.country.toUpperCase() }),
    "Perfil importado. A testar a ligação…",
  );
  const [using, setUsing] = useState<VpnProfile | null>(null);
  const test = useVpnAction((profile: VpnProfile) => api.post(`/vpn/profiles/${encodeURIComponent(profile.id)}/test`), "Teste agendado.", [VPN_KEYS.overview]);
  const remove = useVpnAction((profile: VpnProfile) => api.del(`/vpn/profiles/${encodeURIComponent(profile.id)}`), "Perfil removido.");
  const set = (key: keyof typeof EMPTY) => (e: { target: { value: string } }) => setForm({ ...form, [key]: e.target.value });

  // O .ovpn é lido no navegador e enviado como texto; o servidor reconstrói-o só
  // com diretivas permitidas (sem scripts/plugins, remote IPv4 público).
  const readFile = async (file?: File) => {
    if (!file) return;
    const text = await file.text();
    setForm((current) => ({ ...current, profile: text, name: current.name || file.name.replace(/\.ovpn$/i, "") }));
  };

  const profileState = (profile: VpnOverview["profiles"][number]) => (
    <>
          {profile.testing ? <Badge variant="secondary">A testar…</Badge>
            : profile.queued ? <Badge variant="secondary">Na fila</Badge>
            : profile.test?.healthy ? <Badge variant="success">Funciona</Badge>
            : profile.test ? <span title={profile.test.error}><Badge variant="warning">Falhou</Badge></span>
            : <Badge variant="secondary">Por testar</Badge>}
          {profile.expiresAt && <div className="mt-1 text-xs text-muted-foreground">Expira a {new Date(profile.expiresAt).toLocaleString("pt-PT")}</div>}
    </>
  );

  return (
    <Card>
      <CardHeader className="flex flex-col gap-4 space-y-0 sm:flex-row sm:items-start sm:justify-between">
        <div className="min-w-0 space-y-1">
          <CardTitle>Perfis OpenVPN</CardTitle>
          <CardDescription>
            Carregue um ficheiro .ovpn privado (até 128 KiB). Scripts, plugins e servidores em rede privada são recusados.
            Os perfis ficam no volume do vpn-egress, fora das cópias de segurança.
          </CardDescription>
        </div>
        <Button size="sm" className="shrink-0 self-start" onClick={() => setImporting(true)}><Upload className="h-4 w-4" /> Importar perfil</Button>
      </CardHeader>
      <CardContent>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Nome</TableHead>
              <TableHead className="hidden sm:table-cell">Estado</TableHead>
              <TableHead className="hidden sm:table-cell">País</TableHead>
              <TableHead className="hidden sm:table-cell">Credenciais</TableHead>
              <TableHead className="text-right">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(overview?.profiles ?? []).length === 0 && (
              <TableRow>
                <TableCell colSpan={5} className="py-8 text-center text-sm text-muted-foreground">Nenhum perfil importado.</TableCell>
              </TableRow>
            )}
            {(overview?.profiles ?? []).map((profile) => (
              <TableRow key={profile.id}>
                <TableCell>
                  <div className="break-words font-medium [overflow-wrap:anywhere]">{profile.name}</div>
                  <div className="max-w-[9rem] truncate font-mono text-xs text-muted-foreground sm:max-w-[16rem]" title={profile.id}>{profile.id}</div>
                  <div className="mt-1 sm:hidden">{profileState(profile)}</div>
                </TableCell>
                <TableCell className="hidden sm:table-cell">{profileState(profile)}</TableCell>
                <TableCell className="hidden sm:table-cell">{profile.country ? `${countryFlag(profile.country)} ${profile.country}` : "—"}</TableCell>
                <TableCell className="hidden sm:table-cell">{profile.hasCredentials ? "Sim" : "Não"}</TableCell>
                <TableCell>
                  <div className="flex justify-end gap-1.5">
                  <Button size="sm" aria-label={`Usar ${profile.name}`} onClick={() => setUsing(profile)}>Usar</Button>
                  <Button size="sm" variant="outline" title="Testar" aria-label={`Testar ${profile.name}`} disabled={test.isPending || profile.testing || profile.queued} onClick={() => test.mutate(profile)}>
                    <FlaskConical className="h-4 w-4" />
                    <span className="hidden lg:inline">Testar</span>
                  </Button>
                  <Button size="sm" variant="ghost" title="Remover" aria-label={`Remover ${profile.name}`} onClick={() => setRemoving(profile)}>
                    <Trash2 className="h-4 w-4" />
                    <span className="sr-only">Remover</span>
                  </Button>
                  </div>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </CardContent>
      <Dialog open={importing} onOpenChange={(open) => { if (!open && !add.isPending) { setImporting(false); setForm(EMPTY); } }}>
        <DialogContent className="sm:max-w-2xl">
          <DialogHeader>
            <DialogTitle>Importar perfil OpenVPN</DialogTitle>
            <DialogDescription>Ficheiro .ovpn privado (até 128 KiB). Depois de importado, o perfil é testado automaticamente.</DialogDescription>
          </DialogHeader>
          <form
            id="vpn-profile-form" className="grid gap-3 sm:grid-cols-2"
            onSubmit={(e) => {
              e.preventDefault();
              add.mutate(undefined, { onSuccess: () => { setForm(EMPTY); setImporting(false); } });
            }}
          >
            <div className="space-y-1">
              <Label htmlFor="vpn-name">Nome</Label>
              <Input id="vpn-name" required maxLength={80} value={form.name} onChange={set("name")} />
            </div>
            <div className="space-y-1">
              <Label htmlFor="vpn-country">País (opcional, 2 letras)</Label>
              <Input id="vpn-country" maxLength={2} value={form.country} onChange={set("country")} />
            </div>
            <div className="space-y-1">
              <Label htmlFor="vpn-user">Utilizador (se pedir)</Label>
              <Input id="vpn-user" autoComplete="off" value={form.username} onChange={set("username")} />
            </div>
            <div className="space-y-1">
              <Label htmlFor="vpn-pass">Palavra-passe (se pedir)</Label>
              <Input id="vpn-pass" type="password" autoComplete="new-password" value={form.password} onChange={set("password")} />
            </div>
            <div className="space-y-1 sm:col-span-2">
              <Label htmlFor="vpn-file">Ficheiro .ovpn</Label>
              <Input id="vpn-file" type="file" accept=".ovpn,.conf,text/plain" onChange={(e) => readFile(e.target.files?.[0])} />
              <Textarea
                aria-label="Conteúdo do perfil"
                className="mt-2 h-28 font-mono text-xs"
                placeholder="…ou cole aqui o conteúdo do perfil"
                value={form.profile}
                onChange={set("profile")}
              />
            </div>
          </form>

          <DialogFooter>
            <Button variant="outline" disabled={add.isPending} onClick={() => { setImporting(false); setForm(EMPTY); }}>Cancelar</Button>
            <Button type="submit" form="vpn-profile-form" disabled={add.isPending || !form.profile || !form.name}>
              <Upload className="h-4 w-4" /> {add.isPending ? "A importar…" : "Importar perfil"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
      {using && <UseServerDialog profile={using} onClose={() => setUsing(null)} />}
      <ConfirmDialog
        open={removing !== null}
        onOpenChange={(open) => !open && setRemoving(null)}
        title={`Remover o perfil «${removing?.name ?? ""}»?`}
        description="Dispositivos que usam este perfil ficam sem saída até escolherem outra política."
        confirmLabel="Remover"
        variant="destructive"
        pending={remove.isPending}
        onConfirm={() => removing && remove.mutate(removing, { onSettled: () => setRemoving(null) })}
      />
    </Card>
  );
}
