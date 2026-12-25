import { Server } from "lucide-react";
import { NodeCard } from "@/components/bindnets/NodeCard";
import { allAddresses, serviceRowsForNode, type BindnetNode, type MeshData } from "@/lib/mesh";

interface BindnetCardProps {
  node: BindnetNode;
  data: MeshData;
  onUnlink: (node: BindnetNode) => void;
}

// Outro servidor Bindnet: emparelhado (direto) ou aprendido por rota.
export function BindnetCard({ node, data, onUnlink }: BindnetCardProps) {
  const services = serviceRowsForNode(node, data).length;
  const addresses = node.kind === "direct" ? allAddresses(node).join(" · ") : node.address;
  return (
    <NodeCard node={node} icon={Server} subtitle={addresses} onUnlink={onUnlink}>
      <p className="font-medium">{services === 1 ? "1 serviço" : `${services} serviços`}</p>
      <p className="truncate text-xs text-muted-foreground">{node.domains?.join(", ") || "Sem domínios anunciados"}</p>
    </NodeCard>
  );
}
