import { useState } from "react";
import { History, TriangleAlert } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { formatBytes } from "@/components/diagnostics/format-bytes";
import { backupError, downloadResponse, useBackup } from "@/components/backup/useBackup";

const CONFIRM = "RESTAURAR";

// Restauro a partir de um ficheiro ou de uma cópia guardada neste servidor.
// O backend guarda antes uma cópia do estado atual e só depois substitui.
export function BackupRestoreCard() {
  const { local, invalidate } = useBackup();
  const [file, setFile] = useState<File | null>(null);
  const [localId, setLocalId] = useState("");
  const [passphrase, setPassphrase] = useState("");
  const [confirm, setConfirm] = useState("");
  const [busy, setBusy] = useState(false);
  const [restored, setRestored] = useState<string | null>(null);

  const restore = async () => {
    setBusy(true);
    try {
      const url = localId ? `/api/backup/local/${localId}/restore` : "/api/backup/restore";
      const response = await fetch(url, {
        method: "POST",
        credentials: "include",
        // Cabeçalhos só levam Latin-1: a frase-passe vai percent-encoded.
        headers: { "X-Backup-Passphrase": encodeURIComponent(passphrase), "X-Backup-Confirm": confirm },
        body: localId ? undefined : file,
      });
      if (!response.ok) throw new Error((await response.text()).trim() || response.statusText);
      const result = (await response.json()) as { safetyCopy: string };
      setRestored(result.safetyCopy);
      setConfirm("");
      setPassphrase("");
      toast.success("Configuração restaurada.");
      invalidate();
    } catch (error) {
      backupError(error);
    } finally {
      setBusy(false);
    }
  };
  const download = async (id: string, name: string) => {
    try {
      await downloadResponse(await fetch(`/api/backup/local/${id}/download`, { credentials: "include" }), name);
    } catch (error) {
      backupError(error);
    }
  };

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <History className="h-5 w-5 text-primary" />
          Restaurar
        </CardTitle>
        <CardDescription>
          Substitui toda a configuração pela da cópia. Antes de mexer em qualquer coisa, o Bindnet guarda uma cópia do
          estado atual neste servidor; se essa cópia falhar, o restauro não acontece.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        {restored && (
          <div className="flex gap-2 rounded-md border border-amber-500/40 bg-amber-500/10 p-3 text-sm">
            <TriangleAlert className="mt-0.5 h-4 w-4 shrink-0 text-amber-500" />
            <p>
              Restaurado. O estado anterior ficou em «{restored}». Reinicie o serviço backend para carregar a CA e as
              configurações restauradas; o painel não o reinicia sozinho.
            </p>
          </div>
        )}
        <div className="space-y-2">
          <Label htmlFor="restore-source">Cópia a restaurar</Label>
          <select id="restore-source" className="h-10 w-full rounded-md border bg-background px-2 text-sm" value={localId} onChange={(e) => setLocalId(e.target.value)}>
            <option value="">Ficheiro do computador…</option>
            {(local.data ?? []).map((item) => (
              <option key={item.id} value={item.id}>
                {item.name} · {formatBytes(item.sizeBytes)}
              </option>
            ))}
          </select>
          {!localId && <Input type="file" accept=".bnbk" onChange={(e) => setFile(e.target.files?.[0] ?? null)} />}
          {localId && (
            <Button variant="link" size="sm" className="px-0" onClick={() => download(localId, "bindnet.bnbk")}>
              Descarregar esta cópia
            </Button>
          )}
        </div>
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="space-y-2">
            <Label htmlFor="restore-passphrase">Frase-passe da cópia</Label>
            <Input id="restore-passphrase" type="password" autoComplete="off" value={passphrase} onChange={(e) => setPassphrase(e.target.value)} />
          </div>
          <div className="space-y-2">
            <Label htmlFor="restore-confirm">Escreva {CONFIRM} para confirmar</Label>
            <Input id="restore-confirm" value={confirm} onChange={(e) => setConfirm(e.target.value.toUpperCase())} />
          </div>
        </div>
        <Button variant="destructive" disabled={busy || confirm !== CONFIRM || !passphrase || (!localId && !file)} onClick={restore}>
          {busy ? "A restaurar…" : "Restaurar configuração"}
        </Button>
      </CardContent>
    </Card>
  );
}
