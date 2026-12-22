import { useState } from "react";
import { Download } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { backupError, downloadResponse } from "@/components/backup/useBackup";

// Exportação manual: ficheiro .bnbk cifrado com uma frase-passe.
export function BackupExportCard({ passphraseSet }: { passphraseSet: boolean }) {
  const [passphrase, setPassphrase] = useState("");
  const [busy, setBusy] = useState(false);
  const exportNow = async () => {
    setBusy(true);
    try {
      const response = await fetch("/api/backup/export", {
        method: "POST",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ passphrase }),
      });
      await downloadResponse(response, "bindnet.bnbk");
      setPassphrase("");
    } catch (error) {
      backupError(error);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <Download className="h-5 w-5 text-primary" />
          Exportar agora
        </CardTitle>
        <CardDescription>
          Descarrega toda a configuração (incluindo a chave privada da CA, tokens e vouchers) num ficheiro cifrado. Sem a
          frase-passe o ficheiro não pode ser lido nem restaurado: guarde-a fora deste servidor.
        </CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col gap-3 sm:flex-row sm:items-end">
        <div className="flex-1 space-y-2">
          <Label htmlFor="export-passphrase">Frase-passe (mín. 12 caracteres)</Label>
          <Input
            id="export-passphrase"
            type="password"
            autoComplete="new-password"
            value={passphrase}
            placeholder={passphraseSet ? "vazio = usar a das cópias automáticas" : ""}
            onChange={(e) => setPassphrase(e.target.value)}
          />
        </div>
        <Button disabled={busy || (!passphraseSet && passphrase.length < 12)} onClick={exportNow}>
          Descarregar cópia
        </Button>
      </CardContent>
    </Card>
  );
}
