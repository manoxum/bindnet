import { useState } from "react";
import { X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { isValidPeerAddress } from "@/lib/mesh";
import { usePairingMutations, type Pairing } from "@/lib/pairing";

// Reforço de canal: acrescenta à mão mais um caminho até este Bindnet
// emparelhado. O backend só o guarda depois de confirmar que o canal chega ao
// Bindnet certo (o outro lado tem de provar a chave do emparelhamento).
export function ReinforceChannelDialog({ pairing, onClose }: { pairing: Pairing; onClose: () => void }) {
  const { addChannel, removeChannel } = usePairingMutations();
  const [address, setAddress] = useState("");
  const [error, setError] = useState("");
  const name = pairing.peerName || "o outro Bindnet";

  const submit = () => {
    if (!isValidPeerAddress(address)) return setError("Use host:porta (rede) ou o endereço do gateway Pangolin (https://dominio).");
    setError("");
    addChannel.mutate({ id: pairing.id, address: address.trim() }, { onSuccess: () => setAddress("") });
  };

  return (
    <div className="fixed inset-0 z-40 flex items-end bg-black/60 p-4 backdrop-blur-sm sm:items-center sm:justify-center">
      <div className="max-h-[calc(100dvh-2rem)] w-full overflow-y-auto rounded-xl border bg-background p-5 shadow-elevated sm:max-w-lg">
        <div className="mb-4 flex items-start justify-between gap-4">
          <div>
            <h2 className="break-words text-lg font-semibold leading-snug">Reforçar canal com {name}</h2>
            <p className="mt-1 text-sm text-muted-foreground">
              Acrescente mais um endereço para chegar a {name}. Só é guardado se o teste confirmar que chega mesmo a ele.
            </p>
          </div>
          <Button variant="ghost" size="icon" onClick={onClose} aria-label="Fechar">
            <X className="h-4 w-4" />
          </Button>
        </div>
        <div className="space-y-2">
          <Label htmlFor="reinforce-address">Novo canal</Label>
          <div className="flex flex-col gap-2 sm:flex-row">
            <Input
              id="reinforce-address"
              autoFocus
              placeholder="10.0.0.2:8531 ou https://bindnet.exemplo.com"
              value={address}
              onChange={(event) => setAddress(event.target.value)}
              onKeyDown={(event) => event.key === "Enter" && submit()}
            />
            <Button onClick={submit} disabled={addChannel.isPending || !address.trim()}>
              {addChannel.isPending ? "A testar..." : "Testar e guardar"}
            </Button>
          </div>
          {error && <p className="text-sm text-destructive">{error}</p>}
        </div>
        <div className="mt-5 space-y-2">
          <p className="text-sm font-medium">Canais acrescentados à mão ({pairing.manualChannels.length})</p>
          {pairing.manualChannels.length === 0 ? (
            <p className="text-sm text-muted-foreground">Nenhum. Os outros canais vêm do próprio {name} e atualizam-se sozinhos.</p>
          ) : (
            <div className="divide-y rounded-md border">
              {pairing.manualChannels.map((channel) => (
                <div key={channel} className="flex items-center justify-between gap-3 p-2">
                  <span className="min-w-0 truncate font-mono text-xs">{channel}</span>
                  <Button size="sm" variant="outline" disabled={removeChannel.isPending} onClick={() => removeChannel.mutate({ id: pairing.id, address: channel })}>
                    Remover
                  </Button>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
