import { useState } from "react";
import { X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { OfferValidityField, offerExpiry } from "@/components/bindnets/OfferValidityField";
import { useMeshExposures } from "@/lib/exposures";
import { usePairingMutations, type Pairing } from "@/lib/pairing";

// Escolher os serviços meus (expostos na malha) que este emparelhamento
// partilha com o outro Bindnet: marca-se o que se quer partilhar e guarda-se.
export function ShareServicesDialog({ pairing, onClose }: { pairing: Pairing; onClose: () => void }) {
  const { updateOffer } = usePairingMutations();
  const exposures = useMeshExposures();
  const services = exposures.data?.exposures ?? [];
  const [selected, setSelected] = useState<string[]>(pairing.offerEnabled ? pairing.offerServices : []);
  const [reshare, setReshare] = useState<string[]>(pairing.offerReshare ?? []);
  const [hours, setHours] = useState<number | null>(pairing.offerExpiresAt ? null : 0);
  const name = pairing.peerName || "o outro Bindnet";
  const allSelected = services.length > 0 && services.every((service) => selected.includes(service.fqdn));
  const toggle = (fqdn: string) =>
    setSelected((current) => {
      if (current.includes(fqdn)) {
        setReshare((items) => items.filter((item) => item !== fqdn));
        return current.filter((item) => item !== fqdn);
      }
      return [...current, fqdn];
    });
  const toggleReshare = (fqdn: string) =>
    setReshare((current) => (current.includes(fqdn) ? current.filter((item) => item !== fqdn) : [...current, fqdn]));

  return (
    <div className="fixed inset-0 z-40 flex items-end bg-black/60 p-4 backdrop-blur-sm sm:items-center sm:justify-center">
      <div className="max-h-[calc(100dvh-2rem)] w-full overflow-y-auto rounded-xl border bg-background p-5 shadow-elevated sm:max-w-lg">
        <div className="mb-4 flex items-start justify-between gap-4">
          <div>
            <h2 className="break-words text-lg font-semibold leading-snug">Serviços partilhados com {name}</h2>
            <p className="mt-1 text-sm text-muted-foreground">Marque os serviços seus que {name} pode usar. Com «repartilhar», {name} também os pode oferecer a outros Bindnets (saltos); sem isso, quem estiver mais longe precisa do seu próprio emparelhamento consigo.</p>
          </div>
          <Button variant="ghost" size="icon" onClick={onClose} aria-label="Fechar">
            <X className="h-4 w-4" />
          </Button>
        </div>
        {services.length === 0 ? (
          <p className="text-sm text-muted-foreground">Nenhum serviço exposto na malha. Exponha um serviço na aba Serviços do nó local.</p>
        ) : (
          <div className="max-h-72 space-y-1 overflow-y-auto rounded-md border p-3">
            <label className="flex items-center gap-2 border-b pb-1 text-sm font-medium">
              <input type="checkbox" checked={allSelected} onChange={() => setSelected(allSelected ? [] : services.map((item) => item.fqdn))} />
              Marcar todos ({services.length})
            </label>
            {services.map((service) => (
              <label key={service.fqdn} className="flex items-center gap-2 text-sm">
                <input type="checkbox" checked={selected.includes(service.fqdn)} onChange={() => toggle(service.fqdn)} />
                <span className="truncate font-mono text-xs">{service.fqdn}</span>
                <span className="truncate text-xs text-muted-foreground">({service.service})</span>
                {selected.includes(service.fqdn) && (
                  <span className="ml-auto flex shrink-0 items-center gap-1 text-xs text-muted-foreground">
                    <input type="checkbox" checked={reshare.includes(service.fqdn)} onChange={() => toggleReshare(service.fqdn)} />
                    repartilhar
                  </span>
                )}
              </label>
            ))}
          </div>
        )}
        <OfferValidityField value={hours} onChange={setHours} current={pairing.offerExpiresAt} />
        <div className="mt-5 flex justify-end gap-2">
          <Button variant="outline" onClick={onClose}>
            Cancelar
          </Button>
          <Button disabled={updateOffer.isPending} onClick={() => updateOffer.mutate({ id: pairing.id, services: selected, reshare, offerExpiresAt: offerExpiry(hours, pairing.offerExpiresAt) }, { onSuccess: onClose })}>
            {updateOffer.isPending ? "A guardar..." : "Guardar"}
          </Button>
        </div>
      </div>
    </div>
  );
}
