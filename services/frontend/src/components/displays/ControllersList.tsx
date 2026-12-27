import { Monitor, Smartphone } from "lucide-react";
import { ControlStatusBadge } from "@/components/displays/ControlStatusBadge";
import { EndControlButton } from "@/components/displays/EndControlButton";
import { RemainingValidity } from "@/components/displays/RemainingValidity";
import type { AgentStatus, ControlNode, SessionKind } from "@/lib/remoteControl";

// Nós que só usam este computador (controlam-no ou projetam nele): aqui só se encerram.
export function ControllersList({ sessions, agent }: { sessions: Array<{ kind: SessionKind; node: ControlNode }>; agent: AgentStatus | null }) {
  return (
    <div className="divide-y rounded-lg border bg-card">
      {sessions.map(({ kind, node }) => {
        const Icon = node.mobile ? Smartphone : Monitor;
        return (
          <div key={`${kind}-${node.id}`} className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
            <div className="flex min-w-0 items-center gap-3">
              <Icon className="h-5 w-5 shrink-0 text-muted-foreground" />
              <div className="min-w-0">
                <p className="truncate font-medium" title={node.name}>{node.name}</p>
                <p className="text-xs text-muted-foreground">{kind === "display" ? "Projeta neste computador" : node.screen ? "Rato, teclado, ecrã e som" : "Rato e teclado"}</p>
              </div>
            </div>
            <div className="flex flex-wrap items-center gap-3 sm:shrink-0">
              {kind === "control" && <ControlStatusBadge node={node} agent={agent} />}
              <RemainingValidity expiresAt={node.expiresAt} />
              <EndControlButton node={node} kind={kind} label="Encerrar" />
            </div>
          </div>
        );
      })}
    </div>
  );
}
