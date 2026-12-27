import { useState } from "react";
import { X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { PairingTermsFields, type TermsState } from "@/components/bindnets/PairingTermsFields";
import { ControlRequestSection } from "@/components/displays/ControlRequestSection";
import { expiryFromHours, formatExpiry, usePairingMutations, type Pairing } from "@/lib/pairing";
import { useRemoteControlMutations, type ControlTerms } from "@/lib/remoteControl";

// Aceitar um pedido: mostra a proposta do outro lado e os termos deste.
// Só se oferece se o outro pediu e só se usa o que o outro oferece.
export function PairingAcceptDialog({ pairing, onClose }: { pairing: Pairing; onClose: () => void }) {
  const { accept } = usePairingMutations();
  const { request: requestControl } = useRemoteControlMutations();
  const [control, setControl] = useState<ControlTerms | null>(null);
  const { request: requestDisplay } = useRemoteControlMutations("display");
  const [display, setDisplay] = useState<ControlTerms | null>(null);
  const name = pairing.peerName || "O outro Bindnet";
  const [error, setError] = useState("");
  const [terms, setTerms] = useState<TermsState>({
    offerEnabled: pairing.offerEnabled,
    offerServices: [],
    offerAll: pairing.mobile,
    consume: pairing.peerOfferEnabled,
    validityHours: 24 * 30,
  });

  const submit = () => {
    if (terms.offerEnabled && !terms.offerAll && terms.offerServices.length === 0) return setError("Escolha os serviços que oferece.");
    setError("");
    accept.mutate(
      {
        id: pairing.id,
        terms: {
          offerEnabled: terms.offerEnabled,
          offerServices: terms.offerEnabled && !terms.offerAll ? terms.offerServices : [],
          offerAll: terms.offerEnabled && terms.offerAll,
          consume: terms.consume,
          expiresAt: expiryFromHours(terms.validityHours),
        offerExpiresAt: terms.offerEnabled ? expiryFromHours(terms.offerHours ?? 0) : undefined,
        },
      },
      {
        // Se só o controle falhar, o emparelhamento fica aceite na mesma: avisa à parte.
        onSuccess: () => {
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
        <div className="mb-4 flex items-start justify-between gap-4">
          <div className="min-w-0">
            <h2 className="break-words text-lg font-semibold leading-snug">Aceitar emparelhamento com {name}</h2>
            <p className="mt-1 truncate text-xs text-muted-foreground">fingerprint {pairing.peerFingerprint}</p>
          </div>
          <Button variant="ghost" size="icon" onClick={onClose} aria-label="Fechar">
            <X className="h-4 w-4" />
          </Button>
        </div>
        <div className="mb-4 space-y-1 rounded-md bg-muted/40 p-3 text-sm">
          <p className="font-medium">Proposta de {name}</p>
          <p>{pairing.offerEnabled ? "Pede para usar os seus serviços." : "Não pede para usar os seus serviços."}</p>
          {!pairing.mobile && (
            <p>
              {pairing.peerOfferEnabled
                ? `Oferece: ${pairing.peerOfferServices.join(", ")}.`
                : "Não oferece serviços."}
            </p>
          )}
          <p>Validade pedida: {formatExpiry(pairing.peerExpiresAt)}.</p>
        </div>
        <PairingTermsFields
          value={terms}
          onChange={setTerms}
          peerName={name}
          mobile={pairing.mobile}
          offerLocked={!pairing.offerEnabled}
          consumeLocked={!pairing.peerOfferEnabled}
        />
        <div className="mt-4 space-y-3">
          <ControlRequestSection kind="display" value={display} onChange={setDisplay} peerName={name} mobile={pairing.mobile} />
          <ControlRequestSection value={control} onChange={setControl} peerName={name} mobile={pairing.mobile} />
        </div>
        {error && <p className="mt-3 text-sm text-destructive">{error}</p>}
        <div className="mt-5 flex justify-end gap-2">
          <Button variant="outline" onClick={onClose}>
            Cancelar
          </Button>
          <Button onClick={submit} disabled={accept.isPending}>
            {accept.isPending ? "A aceitar..." : "Aceitar"}
          </Button>
        </div>
      </div>
    </div>
  );
}
