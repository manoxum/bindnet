import { useState } from "react";
import { Inbox } from "lucide-react";
import { Button } from "@/components/ui/button";
import { PairingAcceptDialog } from "@/components/bindnets/PairingAcceptDialog";
import { formatSeen } from "@/lib/mesh";
import { usePairingMutations, usePairings, type Pairing } from "@/lib/pairing";

// Pedidos de emparelhamento recebidos, à espera de decisão.
export function PairingInbox() {
  const pairings = usePairings();
  const { end } = usePairingMutations();
  const [accepting, setAccepting] = useState<Pairing | null>(null);
  const pending = (pairings.data ?? []).filter((pairing) => pairing.status === "pending_in");
  if (pending.length === 0) return null;

  return (
    <div className="rounded-lg border border-amber-500/40 bg-amber-500/5 p-4">
      <div className="mb-3 flex items-center gap-2 font-medium">
        <Inbox className="h-4 w-4" />
        Pedidos de emparelhamento ({pending.length})
      </div>
      <div className="space-y-2">
        {pending.map((pairing) => (
          <div key={pairing.id} className="flex flex-col gap-3 rounded-md border bg-card px-3 py-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="min-w-0 text-sm">
              <p className="truncate font-medium">{pairing.peerName || pairing.peerFingerprint}</p>
              <p className="truncate text-xs text-muted-foreground">
                {[...pairing.channels, pairing.peerGateway].filter(Boolean).join(", ") || "sem canal conhecido"} · {formatSeen(pairing.createdAt)}
              </p>
            </div>
            <div className="flex gap-2">
              <Button size="sm" variant="outline" disabled={end.isPending} onClick={() => end.mutate(pairing.id)}>
                Recusar
              </Button>
              <Button size="sm" onClick={() => setAccepting(pairing)}>
                Rever e aceitar
              </Button>
            </div>
          </div>
        ))}
      </div>
      {accepting && <PairingAcceptDialog pairing={accepting} onClose={() => setAccepting(null)} />}
    </div>
  );
}
