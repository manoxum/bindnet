import { useState } from "react";
import { Activity, Pencil, Plus, Trash2 } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { MonitorTargetDialog } from "@/components/monitor/MonitorTargetDialog";
import { useMonitor, type MonitorTarget } from "@/components/monitor/useMonitor";

const STATUS = {
  up: { label: "No ar", variant: "success" },
  down: { label: "Em baixo", variant: "destructive" },
  unknown: { label: "A verificar", variant: "outline" },
} as const;

export function MonitorTargetsCard() {
  const { targets, save, remove } = useMonitor();
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<MonitorTarget | undefined>();
  const openDialog = (target?: MonitorTarget) => {
    setEditing(target);
    setOpen(true);
  };

  return (
    <Card>
      <CardHeader className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
        <div className="space-y-1.5">
          <CardTitle className="flex items-center gap-2">
            <Activity className="h-5 w-5 text-primary" />
            Disponibilidade
          </CardTitle>
          <CardDescription>
            Sites e portas verificados periodicamente. Um alvo passa a «em baixo» depois de duas falhas seguidas, e cada
            mudança é notificada.
          </CardDescription>
        </div>
        <Button size="sm" onClick={() => openDialog()}>
          <Plus className="h-4 w-4" />
          Novo alvo
        </Button>
      </CardHeader>
      <CardContent className="space-y-2">
        {(targets.data ?? []).map((target) => {
          const status = STATUS[target.status] ?? STATUS.unknown;
          return (
            <div key={target.id} className="flex flex-col gap-2 rounded-md border p-3 sm:flex-row sm:items-center sm:justify-between">
              <div className="min-w-0">
                <p className="flex flex-wrap items-center gap-2 font-medium">
                  {target.name}
                  <Badge variant={status.variant}>{status.label}</Badge>
                  {!target.enabled && <Badge variant="outline">Pausado</Badge>}
                </p>
                <p className="truncate font-mono text-xs text-muted-foreground">{target.target}</p>
                <p className="text-xs text-muted-foreground">
                  {target.status === "up" && `${target.latencyMs} ms · `}
                  {target.lastError && `${target.lastError} · `}
                  a cada {target.intervalSeconds} s
                </p>
              </div>
              <div className="flex gap-1">
                <Button size="sm" variant="outline" aria-label="Editar alvo" onClick={() => openDialog(target)}>
                  <Pencil className="h-4 w-4" />
                </Button>
                <Button size="sm" variant="ghost" aria-label="Remover alvo" onClick={() => remove.mutate(target.id)}>
                  <Trash2 className="h-4 w-4" />
                </Button>
              </div>
            </div>
          );
        })}
        {targets.data?.length === 0 && <p className="text-sm text-muted-foreground">Nenhum alvo configurado.</p>}
      </CardContent>
      <MonitorTargetDialog
        open={open}
        target={editing}
        pending={save.isPending}
        onOpenChange={setOpen}
        onSave={(request) => save.mutate({ id: editing?.id, request }, { onSuccess: () => setOpen(false) })}
      />
    </Card>
  );
}
