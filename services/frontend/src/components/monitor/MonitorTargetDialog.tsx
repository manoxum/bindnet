import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import type { MonitorTarget, MonitorTargetRequest } from "@/components/monitor/useMonitor";

const empty: MonitorTargetRequest = { name: "", kind: "http", target: "https://", intervalSeconds: 60, enabled: true };

interface MonitorTargetDialogProps {
  open: boolean;
  target?: MonitorTarget;
  pending: boolean;
  onOpenChange: (open: boolean) => void;
  onSave: (request: MonitorTargetRequest) => void;
}

export function MonitorTargetDialog({ open, target, pending, onOpenChange, onSave }: MonitorTargetDialogProps) {
  const [form, setForm] = useState<MonitorTargetRequest>(empty);
  useEffect(() => {
    if (open) setForm(target ? { ...target } : empty);
  }, [open, target]);
  const set = (patch: Partial<MonitorTargetRequest>) => setForm((current) => ({ ...current, ...patch }));

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{target ? "Editar alvo" : "Novo alvo"}</DialogTitle>
        </DialogHeader>
        <div className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="monitor-name">Nome</Label>
            <Input id="monitor-name" value={form.name} maxLength={80} onChange={(e) => set({ name: e.target.value })} placeholder="ex.: API de desenvolvimento" />
          </div>
          <div className="grid gap-4 sm:grid-cols-3">
            <div className="space-y-2">
              <Label htmlFor="monitor-kind">Tipo</Label>
              <select
                id="monitor-kind"
                className="h-10 w-full rounded-md border bg-background px-2 text-sm"
                value={form.kind}
                onChange={(e) => {
                  const kind = e.target.value as "http" | "tcp";
                  set({ kind, target: kind === "http" ? "https://" : "" });
                }}
              >
                <option value="http">HTTP(S)</option>
                <option value="tcp">Porta TCP</option>
              </select>
            </div>
            <div className="space-y-2 sm:col-span-2">
              <Label htmlFor="monitor-target">{form.kind === "http" ? "URL" : "Host:porta"}</Label>
              <Input id="monitor-target" value={form.target} onChange={(e) => set({ target: e.target.value })} placeholder={form.kind === "http" ? "https://app.costa.bnet" : "192.168.1.10:5432"} />
            </div>
          </div>
          <div className="space-y-2">
            <Label htmlFor="monitor-interval">Verificar a cada (segundos)</Label>
            <Input id="monitor-interval" type="number" min={30} max={3600} value={form.intervalSeconds} onChange={(e) => set({ intervalSeconds: Number(e.target.value) || 60 })} />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Cancelar
          </Button>
          <Button disabled={pending || !form.name.trim() || !form.target.trim()} onClick={() => onSave(form)}>
            Guardar
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
