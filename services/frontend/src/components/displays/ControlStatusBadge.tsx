import { Badge, type BadgeProps } from "@/components/ui/badge";
import { liveStatus, type ControlTone } from "@/lib/controlText";
import type { AgentStatus, ControlNode } from "@/lib/remoteControl";

const variants: Record<ControlTone, BadgeProps["variant"]> = {
  off: "outline",
  waiting: "secondary",
  on: "success",
  active: "default",
  problem: "warning",
};

export function ControlStatusBadge({ node, agent }: { node: ControlNode; agent: AgentStatus | null }) {
  const { text, tone } = liveStatus(node, agent);
  return <Badge variant={variants[tone]}>{text}</Badge>;
}
