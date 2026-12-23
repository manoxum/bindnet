import { useState } from "react";
import { Trash2, Upload } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { countryFlag } from "@/lib/countries";
import { api } from "@/lib/api";
import { useVpnAction } from "@/components/vpn/useVpn";
import type { VpnOverview, VpnProfile } from "@/components/vpn/vpn-types";

const EMPTY = { name: "", country: "", profile: "", username: "", password: "" };

export function VpnProfilesCard({ overview }: { overview?: VpnOverview }) {
  const [form, setForm] = useState(EMPTY);
  const [removing, setRemoving] = useState<VpnProfile | null>(null);
  const add = useVpnAction(
    () => api.post("/vpn/profiles", { ...form, country: form.country.toUpperCase() }),
    "Perfil importado.",
  );
  const remove = useVpnAction((profile: VpnProfile) => api.del(`/vpn/profiles/${encodeURIComponent(profile.id)}`), "Perfil removido.");
  const set = (key: keyof typeof EMPTY) => (e: { target: { value: string } }) => setForm({ ...form, [key]: e.target.value });

  // O .ovpn é lido no navegador e enviado como texto; o servidor reconstrói-o só
  // com diretivas permitidas (sem scripts/plugins, remote IPv4 público).
  const readFile = async (file?: File) => {
    if (!file) return;
    const text = await file.text();
    setForm((current) => ({ ...current, profile: text, name: current.name || file.name.replace(/\.ovpn$/i, "") }));
  };

  return (
    <Card>
      <CardHeader>
        <CardTitle>Perfis OpenVPN</CardTitle>
        <CardDescription>
          Carregue um ficheiro .ovpn privado (até 128 KiB). Scripts, plugins e servidores em rede privada são recusados.
          Os perfis ficam no volume do vpn-egress, fora das cópias de segurança.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-6">
        <form
          className="grid gap-3 sm:grid-cols-2"
          onSubmit={(e) => {
            e.preventDefault();
            add.mutate(undefined, { onSuccess: () => setForm(EMPTY) });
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
          <div className="sm:col-span-2 sm:text-right">
            <Button type="submit" disabled={add.isPending || !form.profile || !form.name}>
              <Upload className="h-4 w-4" /> Importar perfil
            </Button>
          </div>
        </form>

        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Nome</TableHead>
              <TableHead className="hidden sm:table-cell">País</TableHead>
              <TableHead className="hidden sm:table-cell">Credenciais</TableHead>
              <TableHead className="text-right">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(overview?.profiles ?? []).length === 0 && (
              <TableRow>
                <TableCell colSpan={4} className="text-sm text-muted-foreground">Nenhum perfil importado.</TableCell>
              </TableRow>
            )}
            {(overview?.profiles ?? []).map((profile) => (
              <TableRow key={profile.id}>
                <TableCell>
                  <div className="font-medium">{profile.name}</div>
                  <div className="font-mono text-xs text-muted-foreground">{profile.id}</div>
                </TableCell>
                <TableCell className="hidden sm:table-cell">{profile.country ? `${countryFlag(profile.country)} ${profile.country}` : "—"}</TableCell>
                <TableCell className="hidden sm:table-cell">{profile.hasCredentials ? "Sim" : "Não"}</TableCell>
                <TableCell className="text-right">
                  <Button size="sm" variant="outline" aria-label={`Remover ${profile.name}`} onClick={() => setRemoving(profile)}>
                    <Trash2 className="h-4 w-4" />
                    <span className="hidden sm:inline">Remover</span>
                  </Button>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </CardContent>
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
