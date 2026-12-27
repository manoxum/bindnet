import { useState } from "react";
import { X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { PairingTermsFields, type TermsState } from "@/components/bindnets/PairingTermsFields";
import { ControlRequestSection } from "@/components/displays/ControlRequestSection";
import { isValidPeerAddress } from "@/lib/mesh";
import { expiryFromHours, usePairingMutations } from "@/lib/pairing";
import { useRemoteControlMutations, type ControlTerms } from "@/lib/remoteControl";

interface PairingRequestDialogProps {
  initialAddress: string;
  /** Todos os canais do servidor encontrado na busca (rede e túnel Pangolin): vão guardados no emparelhamento. */
  channels: string[];
  peerName?: string;
  onClose: () => void;
}

// Pedido de emparelhamento: o outro Bindnet só entra na malha depois de o
// aceitar no painel dele, com os termos do lado dele.
export function PairingRequestDialog({ initialAddress, channels, peerName, onClose }: PairingRequestDialogProps) {
  const { request } = usePairingMutations();
  const { request: requestControl } = useRemoteControlMutations();
  const [control, setControl] = useState<ControlTerms | null>(null);
  const { request: requestDisplay } = useRemoteControlMutations("display");
  const [display, setDisplay] = useState<ControlTerms | null>(null);
  const [address, setAddress] = useState(initialAddress);
  const [error, setError] = useState("");
  // Vindo da busca, o endereço é o que o outro Bindnet anunciou: não se edita.
  const fromSearch = channels.length > 0;
  const [terms, setTerms] = useState<TermsState>({ offerEnabled: false, offerServices: [], consume: true, validityHours: 24 * 30 });

  const submit = () => {
    if (!isValidPeerAddress(address)) return setError("Use host:porta (rede) ou o endereço do gateway Pangolin (https://dominio).");
    if (!terms.offerEnabled && !terms.consume && !display && !control) return setError("Escolha pelo menos uma sessão: serviços, ecrã externo ou controle remoto.");
    if (terms.offerEnabled && terms.offerServices.length === 0) return setError("Escolha os serviços que oferece.");
    setError("");
    request.mutate(
      {
        address: address.trim(),
        channels: fromSearch ? channels : undefined,
        offerEnabled: terms.offerEnabled,
        offerServices: terms.offerEnabled ? terms.offerServices : [],
        consume: terms.consume,
        expiresAt: expiryFromHours(terms.validityHours),
        offerExpiresAt: terms.offerEnabled ? expiryFromHours(terms.offerHours ?? 0) : undefined,
      },
      {
        // Se só o controle falhar, o emparelhamento fica pedido na mesma: avisa à parte.
        onSuccess: (pairing) => {
          if (display) requestDisplay.mutate({ id: pairing.id, terms: display });
          if (control) requestControl.mutate({ id: pairing.id, terms: control });
          onClose();
        },
      },
    );
  };

  return (
    <div className="fixed inset-0 z-40 flex items-end bg-black/60 p-4 backdrop-blur-sm sm:items-center sm:justify-center">
      <div className="max-h-[calc(100dvh-2rem)] w-full overflow-y-auto rounded-xl border bg-background p-5 shadow-elevated sm:max-w-lg">
        <div className="mb-5 flex items-start justify-between gap-4">
          <div>
            <h2 className="break-words text-lg font-semibold leading-snug">Pedir emparelhamento</h2>
            <p className="mt-1 text-sm text-muted-foreground">
              {peerName ? `${peerName} tem de aceitar o pedido.` : "O outro Bindnet tem de aceitar o pedido."}
            </p>
          </div>
          <Button variant="ghost" size="icon" onClick={onClose} aria-label="Fechar">
            <X className="h-4 w-4" />
          </Button>
        </div>
        <div className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="pairing-address">Endereço do Bindnet</Label>
            <Input
              id="pairing-address"
              autoFocus={!initialAddress}
              readOnly={fromSearch}
              className={fromSearch ? "bg-muted text-muted-foreground" : undefined}
              placeholder="10.0.0.2:8531 ou https://bindnet.exemplo.com"
              value={address}
              onChange={(event) => setAddress(event.target.value)}
            />
            {fromSearch ? (
              <p className="text-xs text-muted-foreground">
                Todos os canais anunciados por este Bindnet ficam guardados (rede e túnel Pangolin): {channels.join(", ")}.
              </p>
            ) : (
              <p className="text-xs text-muted-foreground">
                Na mesma rede, IP e porta da descoberta. À distância, o túnel Pangolin que o outro Bindnet escolheu como entrada.
              </p>
            )}
          </div>
          <PairingTermsFields value={terms} onChange={setTerms} peerName={peerName || "O outro Bindnet"} />
          <ControlRequestSection kind="display" value={display} onChange={setDisplay} peerName={peerName || "O outro Bindnet"} />
          <ControlRequestSection value={control} onChange={setControl} peerName={peerName || "O outro Bindnet"} />
          {error && <p className="text-sm text-destructive">{error}</p>}
        </div>
        <div className="mt-5 flex justify-end gap-2">
          <Button variant="outline" onClick={onClose}>
            Cancelar
          </Button>
          <Button onClick={submit} disabled={request.isPending}>
            {request.isPending ? "A enviar..." : "Enviar pedido"}
          </Button>
        </div>
      </div>
    </div>
  );
}
