import { Smartphone } from "lucide-react";
import { toast } from "sonner";
import { NodeCard } from "@/components/bindnets/NodeCard";
import { FileUploadButton } from "@/components/files/FileUploadButton";
import type { BindnetNode } from "@/lib/mesh";
import type { Pairing } from "@/lib/pairing";

function released(pairing: Pairing): [string, string] {
  if (pairing.status !== "active") return ["Sem acesso", "Não usa nenhum serviço deste computador"];
  if (pairing.offerAll) return ["Todos os serviços", "Tudo o que este computador resolve"];
  const count = pairing.offerServices.length;
  if (count === 0) return ["Nenhum serviço libertado", "Escolha-os nos detalhes do celular"];
  return [count === 1 ? "1 serviço" : `${count} serviços`, pairing.offerServices.join(", ")];
}

// Celular emparelhado: só consome, por isso mostra o que lhe foi libertado.
export function PhoneCard({ node, pairing, onUnlink }: { node: BindnetNode; pairing: Pairing; onUnlink: (node: BindnetNode) => void }) {
  const [title, detail] = released(pairing);
  return (
    <NodeCard node={node} icon={Smartphone} subtitle="Celular Android" onUnlink={onUnlink}>
      <p className="font-medium">{title}</p>
      <p className="truncate text-xs text-muted-foreground">{detail}</p>
      {pairing.status === "active" && (
        <div className="relative z-10 w-fit pt-3">
          <FileUploadButton
            url={`/api/files/peers/${pairing.id}/upload`}
            label="Enviar ficheiro"
            variant="outline"
            size="sm"
            onUploaded={() => toast.success(`Enviado: já aparece no app de ${pairing.peerName}.`)}
          />
        </div>
      )}
    </NodeCard>
  );
}
