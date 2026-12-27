import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { AssignForm } from "@/components/displays/grid/AssignForm";
import { ScreenSplit } from "@/components/displays/grid/ScreenSplit";
import { SlotDetails } from "@/components/displays/grid/SlotDetails";
import type { useGridActions } from "@/components/displays/grid/useGridActions";
import { cellName, slotName, type Cell, type Sessions, type Slot } from "@/lib/displayGrid";
import type { AgentStatus } from "@/lib/remoteControl";

interface CellDialogProps {
  cell: Cell;
  slot?: Slot;
  sessions: Sessions;
  agent: AgentStatus | null;
  actions: ReturnType<typeof useGridActions>;
  onClose: () => void;
}

export function CellDialog({ cell, slot, sessions, agent, actions, onClose }: CellDialogProps) {
  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>{slot ? slotName(slot) : "Ocupar célula"}</DialogTitle>
          <DialogDescription>Posição: {cellName(cell)} deste computador.</DialogDescription>
        </DialogHeader>
        {slot?.kind === "home" && (
          <p className="text-sm text-muted-foreground">
            Monitor deste computador. Arraste-o para o lado em que está: o Bindnet arruma-o assim no sistema.
          </p>
        )}
        {slot?.node && <ScreenSplit slot={slot} agent={agent} actions={actions} onDone={onClose} />}
        {slot?.node && (
          <SlotDetails
            slot={slot}
            agent={agent}
            onRemove={() => {
              actions.remove(slot);
              onClose();
            }}
          />
        )}
        {(!slot || (slot.node && !slot.monitor)) && (
          <AssignForm
            key={slot ? `${slot.kind}-${slot.node!.id}` : "free"}
            cell={cell}
            slot={slot}
            sessions={sessions}
            busy={actions.busy}
            onAssign={actions.assign}
            onDone={onClose}
          />
        )}
      </DialogContent>
    </Dialog>
  );
}
