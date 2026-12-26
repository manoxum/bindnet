import { useState } from "react";
import { Link } from "react-router-dom";
import { MousePointer2 } from "lucide-react";
import { Button, buttonVariants } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { AcceptControlDialog } from "@/components/displays/AcceptControlDialog";
import { ControlStatusBadge } from "@/components/displays/ControlStatusBadge";
import { EndControlButton } from "@/components/displays/EndControlButton";
import { RemainingValidity } from "@/components/displays/RemainingValidity";
import { RequestControlDialog } from "@/components/displays/RequestControlDialog";
import { modeLabel } from "@/lib/controlText";
import { canRequest, useRemoteControl, useRemoteControlMutations, type ControlNode } from "@/lib/remoteControl";

function agreementText(node: ControlNode) {
  switch (node.state) {
    case "active":
      return `${modeLabel(node.mode, node.name)}${node.screen ? ", com ecrã e som" : ""}.`;
    case "pending_in":
      return `${node.name} pediu o controle remoto e espera a sua resposta.`;
    case "pending_out":
    case "planned":
      return `Pedido enviado: ${node.name} ainda não respondeu.`;
    case "declined":
      return "O último pedido foi recusado.";
    case "ended":
      return "O último acordo terminou.";
    default:
      return "Sem acordo: nenhum dos dois controla o outro.";
  }
}

// Controle remoto com este nó, em resumo; a disposição faz-se em Ecrãs.
export function RemoteControlCard({ pairingId }: { pairingId: string }) {
  const control = useRemoteControl();
  const { end } = useRemoteControlMutations();
  const [dialog, setDialog] = useState<"request" | "accept" | null>(null);
  const node = control.data?.nodes.find((candidate) => candidate.id === pairingId);
  if (!control.data || !node) return null;
  const close = () => setDialog(null);
  const stop = (done: string) => end.mutate({ id: node.id, done });

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex flex-wrap items-center gap-2">
          <MousePointer2 className="h-4 w-4" />
          Controle remoto
          {node.state === "active" && <ControlStatusBadge node={node} agent={control.data.agent} />}
        </CardTitle>
        <CardDescription>{agreementText(node)}</CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>{node.state === "active" && <RemainingValidity expiresAt={node.expiresAt} />}</div>
        <div className="flex flex-wrap gap-2">
          <Link to="/displays" className={buttonVariants({ size: "sm", variant: "outline" })}>
            Abrir Ecrãs
          </Link>
          {canRequest(node) && <Button size="sm" onClick={() => setDialog("request")}>{node.mobile ? "Ativar controle" : "Pedir controle"}</Button>}
          {node.state === "pending_in" && (
            <>
              <Button size="sm" variant="outline" disabled={end.isPending} onClick={() => stop("Pedido recusado.")}>Recusar</Button>
              <Button size="sm" onClick={() => setDialog("accept")}>Rever e aceitar</Button>
            </>
          )}
          {(node.state === "pending_out" || node.state === "planned") && (
            <Button size="sm" variant="outline" disabled={end.isPending} onClick={() => stop("Pedido cancelado.")}>Cancelar pedido</Button>
          )}
          {node.state === "active" && <EndControlButton node={node} />}
        </div>
      </CardContent>
      {dialog === "request" && <RequestControlDialog candidates={[node]} onClose={close} />}
      {dialog === "accept" && <AcceptControlDialog node={node} onClose={close} />}
    </Card>
  );
}
