import { useEffect, useState } from "react";
import { ExternalLink } from "lucide-react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api } from "@/lib/api";
import { backupError, useBackup, type BackupConfig } from "@/components/backup/useBackup";

interface DeviceStart {
  userCode: string;
  verificationUrl: string;
  interval: number;
}

interface GDriveConnectProps {
  form: BackupConfig;
  config: BackupConfig;
  set: (patch: Partial<BackupConfig>) => void;
}

// Liga o Google Drive pelo fluxo de dispositivo: o painel mostra um código
// para introduzir em google.com/device, sem redirect para este domínio.
export function GDriveConnect({ form, config, set }: GDriveConnectProps) {
  const { invalidate, save } = useBackup();
  const [device, setDevice] = useState<DeviceStart | null>(null);

  useEffect(() => {
    if (!device) return;
    const timer = window.setInterval(async () => {
      try {
        const { status } = await api.get<{ status: string }>("/backup/gdrive/connect/status");
        if (status === "pending") return;
        setDevice(null);
        if (status === "connected") toast.success("Google Drive ligado.");
        else toast.error(status === "denied" ? "Acesso recusado no Google." : "O código expirou; tente de novo.");
        invalidate();
      } catch (error) {
        setDevice(null);
        backupError(error);
      }
    }, device.interval * 1000);
    return () => window.clearInterval(timer);
  }, [device, invalidate]);

  const connect = async () => {
    try {
      setDevice(await api.post<DeviceStart>("/backup/gdrive/connect"));
    } catch (error) {
      backupError(error);
    }
  };
  const credentialsSaved = config.gdriveClientId !== "" && config.gdriveClientSecretSet;

  return (
    <div className="space-y-3 rounded-lg border p-4">
      <p className="flex items-center gap-2 text-sm font-medium">
        Google Drive
        {config.gdriveConnected && <Badge variant="success">Ligado</Badge>}
      </p>
      <p className="max-w-3xl text-xs text-muted-foreground">
        Crie, na Google Cloud Console, um cliente OAuth do tipo «TVs and Limited Input devices» com a API do Google Drive
        ativa, e cole aqui o client ID e o client secret. As cópias vão para a pasta «Bindnet» do seu Drive; o Bindnet só
        vê os ficheiros que ele próprio cria. Publique a app OAuth («In production»): em «Testing» o Google invalida
        a ligação ao fim de 7 dias. O scope drive.file não exige verificação.
      </p>
      <div className="grid gap-3 sm:grid-cols-2">
        <div className="space-y-2">
          <Label htmlFor="gdrive-client-id">Client ID</Label>
          <Input id="gdrive-client-id" value={form.gdriveClientId} onChange={(e) => set({ gdriveClientId: e.target.value })} />
        </div>
        <div className="space-y-2">
          <Label htmlFor="gdrive-client-secret">Client secret</Label>
          <Input
            id="gdrive-client-secret"
            type="password"
            autoComplete="off"
            value={form.gdriveClientSecret ?? ""}
            placeholder={config.gdriveClientSecretSet ? "•••••• (guardado)" : ""}
            onChange={(e) => set({ gdriveClientSecret: e.target.value })}
          />
        </div>
      </div>
      {device ? (
        <div className="space-y-2 rounded-md bg-muted p-3 text-sm">
          <p>
            Abra{" "}
            <a className="inline-flex items-center gap-1 break-all font-medium underline" href={device.verificationUrl} target="_blank" rel="noreferrer">
              {device.verificationUrl}
              <ExternalLink className="h-3 w-3" />
            </a>{" "}
            e introduza o código:
          </p>
          <p className="font-mono text-2xl font-semibold tracking-wider">{device.userCode}</p>
          <p className="text-xs text-muted-foreground">A aguardar a autorização…</p>
        </div>
      ) : (
        <div className="flex flex-wrap gap-2">
          <Button variant="outline" size="sm" disabled={!credentialsSaved} onClick={connect}>
            {config.gdriveConnected ? "Ligar outra conta" : "Ligar conta Google"}
          </Button>
          {config.gdriveConnected && (
            <Button variant="ghost" size="sm" onClick={() => save.mutate({ ...config, disconnectGdrive: true })}>
              Desligar
            </Button>
          )}
          {!credentialsSaved && <p className="text-xs text-muted-foreground">Guarde primeiro o client ID e o secret.</p>}
        </div>
      )}
    </div>
  );
}
