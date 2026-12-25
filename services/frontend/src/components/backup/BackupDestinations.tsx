import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { GDriveConnect } from "@/components/backup/GDriveConnect";
import type { BackupConfig } from "@/components/backup/useBackup";

interface BackupDestinationsProps {
  form: BackupConfig;
  config: BackupConfig;
  set: (patch: Partial<BackupConfig>) => void;
}

export function BackupDestinations({ form, config, set }: BackupDestinationsProps) {
  return (
    <div className="space-y-4">
      <h3 className="text-sm font-medium">Destinos</h3>
      <div className="flex items-start gap-3 rounded-lg border p-4">
        <Switch id="backup-local" checked={form.localEnabled} onCheckedChange={(localEnabled) => set({ localEnabled })} />
        <div>
          <Label htmlFor="backup-local">Neste servidor (disco)</Label>
          <p className="text-xs text-muted-foreground">Protege de erros de configuração, não de perder o disco: junte um destino remoto.</p>
        </div>
      </div>
      <div className="space-y-3 rounded-lg border p-4">
        <p className="text-sm font-medium">WebDAV (Nextcloud, ownCloud, NAS…)</p>
        <div className="space-y-2">
          <Label htmlFor="backup-webdav-url">URL da pasta</Label>
          <Input id="backup-webdav-url" value={form.webdavUrl} placeholder="https://nuvem.exemplo/remote.php/dav/files/eu/bindnet/" onChange={(e) => set({ webdavUrl: e.target.value })} />
        </div>
        <div className="grid items-end gap-3 sm:grid-cols-2">
          <div className="space-y-2">
            <Label htmlFor="backup-webdav-user">Utilizador</Label>
            <Input id="backup-webdav-user" value={form.webdavUser} onChange={(e) => set({ webdavUser: e.target.value })} />
          </div>
          <div className="space-y-2">
            <Label htmlFor="backup-webdav-password">Senha (ou senha de aplicação)</Label>
            <Input
              id="backup-webdav-password"
              type="password"
              autoComplete="off"
              value={form.webdavPassword ?? ""}
              placeholder={config.webdavPasswordSet ? "•••••• (guardada)" : ""}
              onChange={(e) => set({ webdavPassword: e.target.value })}
            />
          </div>
        </div>
      </div>
      <GDriveConnect form={form} config={config} set={set} />
    </div>
  );
}
