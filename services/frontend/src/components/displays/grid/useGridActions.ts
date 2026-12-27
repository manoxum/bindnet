import { useMutation, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api } from "@/lib/api";
import { cellKey, holds, type Cell, type Home, type Sessions, type Slot } from "@/lib/displayGrid";
import { layoutAt, layoutAway, swap, type Changes } from "@/lib/displays/moves";
import { canRequest, useRemoteControlMutations, type ControlTerms, type ScreenCells, type SessionKind } from "@/lib/remoteControl";

export interface Assignment {
  id: string;
  kind: SessionKind;
  cell: Cell;
  terms: ControlTerms;
  password?: string;
}

// Ocupar, mover e libertar células: pede a sessão que faltar e grava as posições.
export function useGridActions(sessions: Sessions, slots: Slot[], home: Home) {
  const control = useRemoteControlMutations("control");
  const display = useRemoteControlMutations("display");
  const of = { control, display };
  const client = useQueryClient();
  const saveHome = useMutation({
    mutationFn: (screens: ScreenCells) => api.put("/remote-control/screens", screens),
    onError: (error: Error) => toast.error("Falha ao arrumar os ecrãs", { description: error.message }),
    onSettled: () => client.invalidateQueries({ queryKey: ["remote-control"] }),
  });
  const apply = (changes: Changes) => {
    if (changes.control.length) control.saveLayouts.mutate(changes.control);
    if (changes.display.length) display.saveLayouts.mutate(changes.display);
    if (changes.home) saveHome.mutate(changes.home);
  };
  const remove = (slot: Slot) => {
    if (slot.kind !== "home") of[slot.kind].saveLayouts.mutate([{ id: slot.node!.id, layout: layoutAway(slot.node!) }]);
  };
  const move = (from: Slot, to: Cell) => {
    if (cellKey(from) !== cellKey(to) && (to.x !== 0 || to.y !== 0)) apply(swap(slots, from, to, home));
  };

  const assign = async ({ id, kind, cell, terms, password }: Assignment) => {
    let node = sessions[kind].find((item) => item.id === id);
    if (!node) return;
    const previous = slots.find((slot) => cellKey(slot) === cellKey(cell));
    if (canRequest(node)) node = { ...node, ...(await of[kind].request.mutateAsync({ id, terms, password })), name: node.name };
    else if (!holds(node)) return;
    if (previous?.node && previous.node.id !== id) remove(previous);
    // Um nó ocupa uma modalidade só: a outra sai da grelha.
    const otherKind: SessionKind = kind === "control" ? "display" : "control";
    const other = sessions[otherKind].find((item) => item.id === id);
    if (holds(other)) of[otherKind].saveLayouts.mutate([{ id, layout: layoutAway(other!) }]);
    of[kind].saveLayouts.mutate([{ id, layout: layoutAt(node, cell, kind === "control" && node.state === "active") }]);
  };

  return { move, remove, assign, apply, busy: control.request.isPending || display.request.isPending };
}
