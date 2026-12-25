import { useState } from "react";
import { Pencil, Plus, Trash2 } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { ScheduleDialog } from "@/components/filters/ScheduleDialog";
import { useContentSchedules } from "@/components/filters/useContentSchedules";
import { daysLabel, minutesToTime, type ContentSchedule } from "@/components/filters/schedule-types";

// Controlo parental por horário: aplica-se a dispositivos do hotspot (por
// perfil ou individualmente), por cima dos planos de conteúdo.
export function ParentalSchedulesCard() {
  const { schedules, save, remove } = useContentSchedules();
  const [editing, setEditing] = useState<ContentSchedule | undefined>();
  const [open, setOpen] = useState(false);

  const openDialog = (schedule?: ContentSchedule) => {
    setEditing(schedule);
    setOpen(true);
  };

  return (
    <Card>
      <CardHeader className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
        <div className="min-w-0 space-y-1">
          <CardTitle>Controlo parental por horário</CardTitle>
          <CardDescription>
            Numa janela de horário, um perfil ou dispositivo do hotspot passa a usar outro plano de conteúdo (por
            exemplo, sem internet à noite). Aplica-se em até 15 segundos, no fuso horário das Configurações.
          </CardDescription>
        </div>
        <Button size="sm" className="shrink-0" onClick={() => openDialog()}>
          <Plus className="h-4 w-4" />
          Novo horário
        </Button>
      </CardHeader>
      <CardContent className="space-y-2">
        {(schedules.data ?? []).map((schedule) => (
          <div key={schedule.id} className="flex flex-col gap-2 rounded-lg border p-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="min-w-0">
              <p className="flex flex-wrap items-center gap-2 font-medium">
                {schedule.name}
                {schedule.activeNow && <Badge variant="success">Ativo agora</Badge>}
                {!schedule.enabled && <Badge variant="outline">Desligado</Badge>}
              </p>
              <p className="text-sm text-muted-foreground [overflow-wrap:anywhere]">
                {daysLabel(schedule.days)}, {minutesToTime(schedule.startMinute)}–{minutesToTime(schedule.endMinute)} ·{" "}
                {schedule.targetType === "device" ? `dispositivo ${schedule.targetId}` : "perfil"}
              </p>
            </div>
            <div className="flex shrink-0 justify-end gap-1">
              <Button size="sm" variant="ghost" aria-label="Editar horário" onClick={() => openDialog(schedule)}>
                <Pencil className="h-4 w-4" />
              </Button>
              <Button size="sm" variant="ghost" aria-label="Remover horário" onClick={() => remove.mutate(schedule.id)}>
                <Trash2 className="h-4 w-4" />
              </Button>
            </div>
          </div>
        ))}
        {schedules.data?.length === 0 && <p className="rounded-lg border border-dashed px-4 py-8 text-center text-sm text-muted-foreground">Nenhum horário configurado.</p>}
      </CardContent>
      <ScheduleDialog
        open={open}
        schedule={editing}
        pending={save.isPending}
        onOpenChange={setOpen}
        onSave={(request) => save.mutate({ id: editing?.id, request }, { onSuccess: () => setOpen(false) })}
      />
    </Card>
  );
}
