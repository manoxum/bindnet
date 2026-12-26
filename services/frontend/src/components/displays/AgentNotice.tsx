import { TriangleAlert } from "lucide-react";
import type { AgentStatus } from "@/lib/remoteControl";

// Sem o programa de computador não há quem mova o rato nem mostre o ecrã.
export function AgentNotice({ agent }: { agent: AgentStatus | null }) {
  if (agent && !agent.problem) return null;
  return (
    <div role="status" className="flex gap-3 rounded-lg border border-warning/40 bg-warning/5 p-4 text-sm">
      <TriangleAlert className="mt-0.5 h-4 w-4 shrink-0 text-warning" />
      <div className="min-w-0 space-y-1">
        <p className="font-medium">{agent ? "O programa Bindnet tem um problema" : "O programa Bindnet não está aberto neste computador"}</p>
        <p className="text-muted-foreground [overflow-wrap:anywhere]">
          {agent ? agent.problem : "Abra-o e entre com a sua conta: é ele que partilha o rato e o teclado e mostra o ecrã. Até lá, nada disto funciona."}
        </p>
      </div>
    </div>
  );
}
