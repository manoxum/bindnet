import { useState } from "react";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { sessionNames, useRemoteControlMutations, type ControlNode, type SessionKind } from "@/lib/remoteControl";

// Encerrar um acordo ativo, com confirmação.
export function EndControlButton({ node, label = "Encerrar controle", kind = "control" }: { node: ControlNode; label?: string; kind?: SessionKind }) {
  const { end } = useRemoteControlMutations(kind);
  const [confirm, setConfirm] = useState(false);
  return (
    <>
      <Button size="sm" variant="outline" className="text-destructive hover:text-destructive" onClick={() => setConfirm(true)}>
        {label}
      </Button>
      <ConfirmDialog
        open={confirm}
        onOpenChange={setConfirm}
        title={`Encerrar ${sessionNames[kind]}`}
        description={`A sessão de ${sessionNames[kind]} com ${node.name} acaba já deste lado e o outro é avisado. O emparelhamento e as outras sessões mantêm-se.`}
        confirmLabel="Encerrar"
        variant="destructive"
        pending={end.isPending}
        onConfirm={() => end.mutate({ id: node.id, done: "Sessão encerrada." }, { onSuccess: () => setConfirm(false) })}
      />
    </>
  );
}
