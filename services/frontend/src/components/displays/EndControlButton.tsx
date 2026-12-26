import { useState } from "react";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { useRemoteControlMutations, type ControlNode } from "@/lib/remoteControl";

// Encerrar um acordo ativo, com confirmação.
export function EndControlButton({ node, label = "Encerrar controle" }: { node: ControlNode; label?: string }) {
  const { end } = useRemoteControlMutations();
  const [confirm, setConfirm] = useState(false);
  return (
    <>
      <Button size="sm" variant="outline" className="text-destructive hover:text-destructive" onClick={() => setConfirm(true)}>
        {label}
      </Button>
      <ConfirmDialog
        open={confirm}
        onOpenChange={setConfirm}
        title="Encerrar controle"
        description={`O controle remoto com ${node.name} acaba já deste lado e o outro é avisado. O emparelhamento mantém-se: serviços e ficheiros continuam partilhados.`}
        confirmLabel="Encerrar controle"
        variant="destructive"
        pending={end.isPending}
        onConfirm={() => end.mutate({ id: node.id, done: "Controle encerrado." }, { onSuccess: () => setConfirm(false) })}
      />
    </>
  );
}
