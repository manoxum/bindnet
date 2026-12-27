import { useState } from "react";
import { X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { OfferValidityField, offerExpiry } from "@/components/bindnets/OfferValidityField";
import { MobileServicesFields } from "@/components/bindnets/MobileServicesFields";
import { usePairingMutations, type Pairing } from "@/lib/pairing";

// Mudar o que um celular já emparelhado pode usar.
export function MobileShareDialog({ pairing, onClose }: { pairing: Pairing; onClose: () => void }) {
  const { updateOffer } = usePairingMutations();
  const [all, setAll] = useState(!!pairing.offerAll);
  const [services, setServices] = useState(pairing.offerServices);
  const [hours, setHours] = useState<number | null>(pairing.offerExpiresAt ? null : 0);
  const save = () =>
    updateOffer.mutate(
      { id: pairing.id, services: all ? [] : services, reshare: [], all, offerExpiresAt: offerExpiry(hours, pairing.offerExpiresAt) },
      { onSuccess: onClose },
    );

  return (
    <div className="fixed inset-0 z-40 flex items-end bg-black/60 p-4 backdrop-blur-sm sm:items-center sm:justify-center">
      <div className="max-h-[calc(100dvh-2rem)] w-full overflow-y-auto rounded-xl border bg-background p-5 shadow-elevated sm:max-w-lg">
        <div className="mb-4 flex items-start justify-between gap-4">
          <h2 className="break-words text-lg font-semibold leading-snug">Serviços para {pairing.peerName || "o celular"}</h2>
          <Button variant="ghost" size="icon" onClick={onClose} aria-label="Fechar">
            <X className="h-4 w-4" />
          </Button>
        </div>
        <MobileServicesFields
          all={all}
          services={services}
          onChange={(nextAll, nextServices) => {
            setAll(nextAll);
            setServices(nextServices);
          }}
        />
        <OfferValidityField value={hours} onChange={setHours} current={pairing.offerExpiresAt} />
        <div className="mt-5 flex justify-end gap-2">
          <Button variant="outline" onClick={onClose}>
            Cancelar
          </Button>
          <Button disabled={updateOffer.isPending} onClick={save}>
            {updateOffer.isPending ? "A guardar..." : "Guardar"}
          </Button>
        </div>
      </div>
    </div>
  );
}
