import { useState } from "react";
import { Inbox, Send } from "lucide-react";
import { Button } from "@/components/ui/button";
import { AcceptControlDialog } from "@/components/displays/AcceptControlDialog";
import { durationLabel, modeLabel } from "@/lib/controlText";
import { useRemoteControlMutations, type ControlNode, type SessionKind } from "@/lib/remoteControl";
import { cn } from "@/lib/utils";

function termsText(node: ControlNode, kind: SessionKind) {
  return [modeLabel(node.mode, node.name, kind), kind === "control" && node.screen && "com ecrã e som", durationLabel(node.minutes).toLowerCase()].filter(Boolean).join(" · ");
}

// Pedidos de controle por responder: os recebidos decidem-se aqui, os enviados
// só se podem cancelar.
export function ControlRequests({ nodes, kind = "control" }: { nodes: ControlNode[]; kind?: SessionKind }) {
  const { end } = useRemoteControlMutations(kind);
  const [accepting, setAccepting] = useState<ControlNode | null>(null);
  const received = nodes.filter((node) => node.state === "pending_in");
  const sent = nodes.filter((node) => node.state === "pending_out" || node.state === "planned");

  const group = (list: ControlNode[], incoming: boolean) =>
    list.length > 0 && (
      <section className={cn("rounded-lg border p-4", incoming ? "border-warning/40 bg-warning/5" : "bg-card")}>
        <h2 className="mb-3 flex items-center gap-2 font-medium">
          {incoming ? <Inbox className="h-4 w-4" /> : <Send className="h-4 w-4" />}
          {incoming ? (kind === "control" ? "Pedidos de controle" : "Pedidos de ecrã externo") : "Pedidos enviados"} ({list.length})
        </h2>
        <div className="space-y-2">
          {list.map((node) => (
            <div key={node.id} className="flex flex-col gap-3 rounded-md border bg-card px-3 py-3 sm:flex-row sm:items-center sm:justify-between">
              <div className="min-w-0 text-sm">
                <p className="truncate font-medium">{node.name}</p>
                <p className="text-xs text-muted-foreground">{termsText(node, kind)}</p>
              </div>
              <div className="flex shrink-0 gap-2">
                <Button
                  size="sm"
                  variant="outline"
                  disabled={end.isPending}
                  onClick={() => end.mutate({ id: node.id, done: incoming ? "Pedido recusado." : "Pedido cancelado." })}
                >
                  {incoming ? "Recusar" : "Cancelar pedido"}
                </Button>
                {incoming && (
                  <Button size="sm" onClick={() => setAccepting(node)}>
                    Rever e aceitar
                  </Button>
                )}
              </div>
            </div>
          ))}
        </div>
      </section>
    );

  return (
    <>
      {group(received, true)}
      {group(sent, false)}
      {accepting && <AcceptControlDialog node={accepting} kind={kind} onClose={() => setAccepting(null)} />}
    </>
  );
}
