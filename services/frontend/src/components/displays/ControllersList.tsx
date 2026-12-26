import { Monitor, Smartphone } from "lucide-react";
import { ControlStatusBadge } from "@/components/displays/ControlStatusBadge";
import { EndControlButton } from "@/components/displays/EndControlButton";
import { RemainingValidity } from "@/components/displays/RemainingValidity";
import type { AgentStatus, ControlNode } from "@/lib/remoteControl";

// Nós que só recebem controle sobre este computador: aqui só se podem encerrar.
export function ControllersList({ nodes, agent }: { nodes: ControlNode[]; agent: AgentStatus | null }) {
  return (
    <div className="divide-y rounded-lg border bg-card">
      {nodes.map((node) => {
        const Icon = node.mobile ? Smartphone : Monitor;
        return (
          <div key={node.id} className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
            <div className="flex min-w-0 items-center gap-3">
              <Icon className="h-5 w-5 shrink-0 text-muted-foreground" />
              <div className="min-w-0">
                <p className="truncate font-medium" title={node.name}>{node.name}</p>
                <p className="text-xs text-muted-foreground">{node.screen ? "Rato, teclado, ecrã e som" : "Rato e teclado"}</p>
              </div>
            </div>
            <div className="flex flex-wrap items-center gap-3 sm:shrink-0">
              <ControlStatusBadge node={node} agent={agent} />
              <RemainingValidity expiresAt={node.expiresAt} />
              <EndControlButton node={node} label="Encerrar" />
            </div>
          </div>
        );
      })}
    </div>
  );
}
