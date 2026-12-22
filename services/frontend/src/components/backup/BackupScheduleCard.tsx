import { useEffect, useState } from "react";
import { CalendarClock } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { BackupDestinations } from "@/components/backup/BackupDestinations";
import { useBackup, type BackupConfig } from "@/components/backup/useBackup";

// Cópias automáticas: frase-passe guardada no servidor, intervalo,
// retenção e destinos.
export function BackupScheduleCard({ config }: { config: BackupConfig }) {
  const { save, runNow } = useBackup();
  const [form, setForm] = useState<BackupConfig>(config);
  useEffect(() => setForm({ ...config, passphrase: "", webdavPassword: "", gdriveClientSecret: "" }), [config]);
  const set = (patch: Partial<BackupConfig>) => setForm((current) => ({ ...current, ...patch }));

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <CalendarClock className="h-5 w-5 text-primary" />
          Cópias automáticas
        </CardTitle>
        <CardDescription>
          {config.lastRunAt
            ? `Última cópia: ${new Date(config.lastRunAt).toLocaleString("pt-PT")}${config.lastError ? ` (com falhas: ${config.lastError})` : ""}.`
            : "Ainda não foi feita nenhuma cópia automática."}
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-5">
        <div className="flex items-center gap-3">
          <Switch id="backup-schedule" checked={form.scheduleEnabled} onCheckedChange={(scheduleEnabled) => set({ scheduleEnabled })} />
          <Label htmlFor="backup-schedule">Fazer cópias automaticamente</Label>
        </div>
        <div className="grid gap-4 sm:grid-cols-3">
          <div className="space-y-2">
            <Label htmlFor="backup-interval">A cada (horas)</Label>
            <Input id="backup-interval" type="number" min={1} max={720} value={form.intervalHours} onChange={(e) => set({ intervalHours: Number(e.target.value) || 24 })} />
          </div>
          <div className="space-y-2">
            <Label htmlFor="backup-keep">Manter (cópias por destino)</Label>
            <Input id="backup-keep" type="number" min={1} max={100} value={form.keepCount} onChange={(e) => set({ keepCount: Number(e.target.value) || 7 })} />
          </div>
          <div className="space-y-2">
            <Label htmlFor="backup-passphrase">Frase-passe</Label>
            <Input
              id="backup-passphrase"
              type="password"
              autoComplete="new-password"
              value={form.passphrase ?? ""}
              placeholder={config.passphraseSet ? "•••••• (guardada)" : "mín. 12 caracteres"}
              onChange={(e) => set({ passphrase: e.target.value })}
            />
          </div>
        </div>
        <p className="text-xs text-muted-foreground">
          A frase-passe fica guardada no servidor para cifrar as cópias automáticas: protege as cópias nos destinos, não
          contra quem tenha acesso à base de dados. Guarde-a também fora daqui, porque é ela que permite restaurar.
        </p>
        <BackupDestinations form={form} config={config} set={set} />
      </CardContent>
      <CardFooter className="flex flex-col gap-2 border-t pt-4 sm:flex-row sm:justify-end">
        <Button variant="outline" disabled={runNow.isPending || !config.passphraseSet} onClick={() => runNow.mutate()}>
          {runNow.isPending ? "A copiar…" : "Fazer cópia agora"}
        </Button>
        <Button disabled={save.isPending} onClick={() => save.mutate(form)}>
          Guardar
        </Button>
      </CardFooter>
    </Card>
  );
}
