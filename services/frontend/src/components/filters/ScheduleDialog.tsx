import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useContentPlans } from "@/components/hotspot/useHotspotContent";
import { ScheduleDaysPicker } from "@/components/filters/ScheduleDaysPicker";
import { ScheduleTargetFields } from "@/components/filters/ScheduleTargetFields";
import {
  minutesToTime,
  timeToMinutes,
  type ContentSchedule,
  type ContentScheduleRequest,
} from "@/components/filters/schedule-types";

const NO_INTERNET = "__no_internet__";

const emptyRequest: ContentScheduleRequest = {
  name: "Hora de dormir",
  targetType: "profile",
  targetId: "",
  planId: NO_INTERNET,
  noInternet: true,
  days: [1, 2, 3, 4, 5, 6, 7],
  startMinute: 22 * 60,
  endMinute: 7 * 60,
  enabled: true,
};

interface ScheduleDialogProps {
  open: boolean;
  schedule?: ContentSchedule;
  pending: boolean;
  onOpenChange: (open: boolean) => void;
  onSave: (request: ContentScheduleRequest) => void;
}

export function ScheduleDialog({ open, schedule, pending, onOpenChange, onSave }: ScheduleDialogProps) {
  const plans = useContentPlans();
  const [form, setForm] = useState<ContentScheduleRequest>(emptyRequest);

  useEffect(() => {
    if (!open) return;
    setForm(schedule ? { ...schedule, noInternet: false } : emptyRequest);
  }, [open, schedule]);

  const set = (patch: Partial<ContentScheduleRequest>) => setForm((current) => ({ ...current, ...patch }));
  const valid = form.name.trim() && form.targetId && form.days.length > 0 && form.startMinute !== form.endMinute;

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{schedule ? "Editar horário" : "Novo horário"}</DialogTitle>
        </DialogHeader>
        <div className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="schedule-name">Nome</Label>
            <Input id="schedule-name" value={form.name} maxLength={80} onChange={(e) => set({ name: e.target.value })} />
          </div>
          <ScheduleTargetFields
            targetType={form.targetType}
            targetId={form.targetId}
            onChange={(targetType, targetId) => set({ targetType, targetId })}
          />
          <div className="space-y-2">
            <Label htmlFor="schedule-plan">Durante a janela</Label>
            <select
              id="schedule-plan"
              className="h-10 w-full rounded-md border bg-background px-2 text-sm"
              value={form.noInternet ? NO_INTERNET : form.planId}
              onChange={(e) =>
                e.target.value === NO_INTERNET
                  ? set({ noInternet: true, planId: NO_INTERNET })
                  : set({ noInternet: false, planId: e.target.value })
              }
            >
              <option value={NO_INTERNET}>Sem internet (bloquear todos os sites)</option>
              {(plans.data ?? []).map((plan) => (
                <option key={plan.id} value={plan.id}>
                  Plano: {plan.name}
                </option>
              ))}
            </select>
          </div>
          <ScheduleDaysPicker value={form.days} onChange={(days) => set({ days })} />
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-2">
              <Label htmlFor="schedule-start">Das</Label>
              <Input id="schedule-start" type="time" value={minutesToTime(form.startMinute)} onChange={(e) => set({ startMinute: timeToMinutes(e.target.value) })} />
            </div>
            <div className="space-y-2">
              <Label htmlFor="schedule-end">Até</Label>
              <Input id="schedule-end" type="time" value={minutesToTime(form.endMinute)} onChange={(e) => set({ endMinute: timeToMinutes(e.target.value) })} />
            </div>
          </div>
          {form.endMinute < form.startMinute && (
            <p className="text-xs text-muted-foreground">Atravessa a meia-noite: termina no dia seguinte.</p>
          )}
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Cancelar
          </Button>
          <Button disabled={!valid || pending} onClick={() => onSave(form)}>
            Guardar
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
