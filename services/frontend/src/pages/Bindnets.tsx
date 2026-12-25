import { useState } from "react";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { useMeshData, type BindnetNode } from "@/lib/mesh";
import { usePairingMutations } from "@/lib/pairing";
import { BindnetList } from "@/components/bindnets/BindnetList";
import { LocalBindnetPanel } from "@/components/bindnets/LocalBindnetPanel";
import { PairingInbox } from "@/components/bindnets/PairingInbox";
import { usePageHeader } from "@/hooks/usePageHeader";

export function BindnetsPage() {
  usePageHeader({ title: "Servidores Bindnet", description: "Este servidor, os Bindnets e os celulares ligados a ele." });

  const [revokeTarget, setRevokeTarget] = useState<BindnetNode | null>(null);
  const mesh = useMeshData();
  const { end } = usePairingMutations();
  const data = mesh.data;

  return (
    <div className="space-y-10">
      <PairingInbox />
      <LocalBindnetPanel node={data?.nodes.find((node) => node.kind === "local")} data={data} />
      <BindnetList data={data} onUnlink={setRevokeTarget} />
      <ConfirmDialog
        open={!!revokeTarget}
        onOpenChange={(open) => !open && setRevokeTarget(null)}
        title="Terminar emparelhamento"
        description={
          revokeTarget
            ? `O emparelhamento com ${revokeTarget.name} deixa de valer já deste lado (rotas, túneis e acessos param) e o outro Bindnet é avisado.`
            : undefined
        }
        confirmLabel="Terminar"
        variant="destructive"
        pending={end.isPending}
        onConfirm={() => revokeTarget?.pairing && end.mutate(revokeTarget.pairing.id, { onSuccess: () => setRevokeTarget(null) })}
      />
    </div>
  );
}
