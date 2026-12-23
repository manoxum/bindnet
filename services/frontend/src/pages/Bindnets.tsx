import { useState } from "react";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { useMeshData, type BindnetNode } from "@/lib/mesh";
import { usePairingMutations } from "@/lib/pairing";
import { AddBindnetFab } from "@/components/bindnets/AddBindnetFab";
import { BindnetList } from "@/components/bindnets/BindnetList";
import { MeshModeCard } from "@/components/bindnets/MeshModeCard";
import { LocationToggle } from "@/components/bindnets/LocationToggle";
import { PairingInbox } from "@/components/bindnets/PairingInbox";
import { usePageHeader } from "@/hooks/usePageHeader";

export function BindnetsPage() {
  usePageHeader({ title: "Servidores Bindnet", description: "Emparelhamentos, serviços e rotas da malha." });

  const [revokeTarget, setRevokeTarget] = useState<BindnetNode | null>(null);
  const mesh = useMeshData();
  const { end } = usePairingMutations();
  const data = mesh.data;
  const nodes = data?.nodes ?? [];

  return (
    <div className="space-y-6">
      <PairingInbox />
      <MeshModeCard />
      <LocationToggle />
      <BindnetList nodes={nodes} data={data} isLoading={mesh.isLoading} onUnlink={setRevokeTarget} />
      <AddBindnetFab pairings={data?.pairings} />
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
