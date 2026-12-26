import { DisplayShape } from "@/components/displays/DisplayShape";
import { nodesOn } from "@/lib/displayLayout";
import type { AgentStatus, ControlNode, Side } from "@/lib/remoteControl";
import { cn } from "@/lib/utils";

const strips: Record<Side, string> = {
  left: "-left-1.5 inset-y-0 w-1 flex-col",
  right: "-right-1.5 inset-y-0 w-1 flex-col",
  top: "-top-1.5 inset-x-0 h-1",
  bottom: "-bottom-1.5 inset-x-0 h-1",
};

// Este computador, com cada borda dividida pelos nós que lá estão.
export function ThisComputer({ nodes, agent }: { nodes: ControlNode[]; agent: AgentStatus | null }) {
  return (
    <div data-center className="flex w-full min-w-0 items-center justify-center px-2 py-1.5 [--tile:4.5rem] sm:[--tile:8rem]">
      <DisplayShape width={agent?.width} height={agent?.height} className="border-foreground/60 bg-background">
        <span className="min-w-0 px-1 text-center leading-tight">
          <span className="block truncate text-xs font-semibold sm:text-sm">{agent?.host || "Este computador"}</span>
          {agent?.host && <span className="hidden text-xs text-muted-foreground sm:block">Este computador</span>}
        </span>
        {(Object.keys(strips) as Side[]).map((side) => (
          <span key={side} aria-hidden className={cn("absolute flex gap-1", strips[side])}>
            {nodesOn(nodes, side).map((node) => (
              <span key={node.id} className={cn("flex-1 rounded-full", node.enabled ? "bg-primary" : "bg-muted-foreground/40")} />
            ))}
          </span>
        ))}
      </DisplayShape>
    </div>
  );
}
