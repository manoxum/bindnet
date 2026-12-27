import { useState } from "react";
import { BindnetSection } from "@/components/bindnets/BindnetSection";
import { EndControlButton } from "@/components/displays/EndControlButton";
import { CellDialog } from "@/components/displays/grid/CellDialog";
import { DisplayGrid } from "@/components/displays/grid/DisplayGrid";
import { useGridActions } from "@/components/displays/grid/useGridActions";
import { cellKey, holds, slotsOf, type Cell, type Home, type Sessions } from "@/lib/displayGrid";
import { sessionNames, type AgentStatus, type SessionKind } from "@/lib/remoteControl";

// A grelha e o diálogo da célula, mais as sessões que ainda não têm sítio.
export function ScreenArrangement({ sessions, agent, home }: { sessions: Sessions; agent: AgentStatus | null; home: Home }) {
  const [open, setOpen] = useState<Cell | null>(null);
  const slots = slotsOf(sessions, home, (id) => agent?.nodes?.[id]?.screens ?? []);
  const actions = useGridActions(sessions, slots, home);
  const loose = (["control", "display"] as SessionKind[]).flatMap((kind) =>
    sessions[kind].filter((node) => holds(node) && !slots.some((slot) => slot.node?.id === node.id)).map((node) => ({ kind, node })),
  );

  return (
    <BindnetSection title="Disposição dos ecrãs" description="Escolha que nó fica de cada lado deste computador." count={slots.length} actions={null}>
      <DisplayGrid slots={slots} agent={agent} onOpen={setOpen} onMove={actions.move} />
      {loose.length > 0 && (
        <ul aria-label="Sessões sem posição" className="mt-3 divide-y rounded-lg border bg-card">
          {loose.map(({ kind, node }) => (
            <li key={`${kind}-${node.id}`} className="flex flex-col gap-2 p-3 text-sm sm:flex-row sm:items-center sm:justify-between">
              <span className="min-w-0 truncate">
                <strong className="font-medium">{node.name}</strong>
                <span className="text-muted-foreground"> · {sessionNames[kind]} sem posição</span>
              </span>
              <EndControlButton node={node} kind={kind} label="Encerrar" />
            </li>
          ))}
        </ul>
      )}
      {open && (
        <CellDialog
          cell={open}
          slot={slots.find((slot) => cellKey(slot) === cellKey(open))}
          sessions={sessions}
          agent={agent}
          actions={actions}
          onClose={() => setOpen(null)}
        />
      )}
    </BindnetSection>
  );
}
