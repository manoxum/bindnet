import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { ControlTermsFields } from "@/components/displays/ControlTermsFields";
import { sessionNames, useRemoteControlMutations, type ControlNode, type ControlTerms, type SessionKind } from "@/lib/remoteControl";

// Aceitar um pedido de controle, tal como veio ou com menos.
export function AcceptControlDialog({ node, onClose, kind = "control" }: { node: ControlNode; onClose: () => void; kind?: SessionKind }) {
  const { accept } = useRemoteControlMutations(kind);
  // O pedido fica como estava ao abrir: a lista relê-se por baixo do diálogo.
  const [asked] = useState<ControlTerms>({ mode: node.mode, minutes: node.minutes, screen: node.screen });
  const [terms, setTerms] = useState(asked);

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Aceitar {sessionNames[kind]} com {node.name}</DialogTitle>
          <DialogDescription>Pode aceitar o que foi pedido ou menos. Qualquer lado encerra quando quiser.</DialogDescription>
        </DialogHeader>
        <ControlTermsFields value={terms} onChange={setTerms} peerName={node.name} asked={asked} kind={kind} />
        <DialogFooter>
          <Button variant="outline" onClick={onClose}>
            Cancelar
          </Button>
          <Button disabled={accept.isPending} onClick={() => accept.mutate({ id: node.id, terms }, { onSuccess: onClose })}>
            {accept.isPending ? "A aceitar..." : "Aceitar"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
