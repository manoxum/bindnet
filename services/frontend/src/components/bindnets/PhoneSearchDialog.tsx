import { useState } from "react";
import { Radar, Smartphone } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { EmptyState } from "@/components/bindnets/EmptyState";
import { PairingTermsFields, type TermsState } from "@/components/bindnets/PairingTermsFields";
import { expiryFromHours, isOpenPairing, pairingStatusLabel, usePairings } from "@/lib/pairing";
import { usePhoneSearch, useRequestPhone, type FoundPhone } from "@/lib/phoneSearch";

const initialTerms: TermsState = { offerEnabled: true, offerServices: [], offerAll: true, consume: false, validityHours: 24 * 30 };

// Emparelhamento começado no computador: procura celulares com o app aberto,
// escolhe-se o que se lhes liberta e a pessoa aceita no celular.
export function PhoneSearchDialog({ onClose }: { onClose: () => void }) {
  const [phone, setPhone] = useState<FoundPhone | null>(null);
  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle className="break-words">{phone ? `Emparelhar com ${phone.nodeName || "o celular"}` : "Procurar celular"}</DialogTitle>
          <DialogDescription>
            {phone
              ? "Escolha o que este celular pode usar. O pedido aparece no ecrã dele para ser aceite."
              : "Abra o app Bindnet no celular, no ecrã de emparelhar, com ele na mesma rede deste computador."}
          </DialogDescription>
        </DialogHeader>
        {phone ? <PhoneTerms phone={phone} onBack={() => setPhone(null)} onSent={onClose} /> : <PhoneResults onSelect={setPhone} />}
      </DialogContent>
    </Dialog>
  );
}

function PhoneResults({ onSelect }: { onSelect: (phone: FoundPhone) => void }) {
  const search = usePhoneSearch();
  const pairings = usePairings();
  // Um pedido por responder pode ser repetido; um celular já emparelhado, não.
  const paired = new Map((pairings.data ?? []).filter(isOpenPairing).map((pairing) => [pairing.peerFingerprint, pairing]));
  const phones = search.data ?? [];
  return (
    <div className="space-y-4">
      {search.isFetching ? (
        <div className="space-y-2" role="status">
          <div className="h-16 animate-pulse rounded-md border bg-muted/30" />
          <p className="text-center text-xs text-muted-foreground">A procurar na rede. Pode demorar até cerca de 15 segundos.</p>
        </div>
      ) : search.isError ? (
        <p className="text-sm text-destructive">Não foi possível procurar na rede: {search.error.message}</p>
      ) : phones.length === 0 ? (
        <EmptyState label="Nenhum celular encontrado. Abra o app no ecrã de emparelhar, confirme que «Visível na rede» está ligado e que o celular e este computador estão na mesma rede. Se o app não mostra «Visível na rede», atualize-o em «Obter o app»." />
      ) : (
        <ul className="space-y-2">
          {phones.map((item) => {
            const pairing = paired.get(item.fingerprint);
            return (
              <li key={item.fingerprint} className="flex items-center gap-3 rounded-md border px-3 py-3">
                <Smartphone className="h-5 w-5 shrink-0 text-muted-foreground" />
                <div className="min-w-0 flex-1">
                  <p className="line-clamp-2 break-words text-sm font-medium">{item.nodeName || item.address}</p>
                  <p className="truncate font-mono text-xs text-muted-foreground">{item.address.split(":")[0]}</p>
                  {pairing && <p className="text-xs text-primary">{pairingStatusLabel(pairing)}</p>}
                </div>
                {pairing?.state !== "active" && (
                  <Button size="sm" className="shrink-0" onClick={() => onSelect(item)}>
                    Emparelhar
                  </Button>
                )}
              </li>
            );
          })}
        </ul>
      )}
      <Button variant="outline" className="w-full" disabled={search.isFetching} onClick={() => void search.refetch()}>
        <Radar className="h-4 w-4" />
        {search.isFetching ? "A procurar…" : "Procurar de novo"}
      </Button>
    </div>
  );
}

function PhoneTerms({ phone, onBack, onSent }: { phone: FoundPhone; onBack: () => void; onSent: () => void }) {
  const request = useRequestPhone();
  const [terms, setTerms] = useState(initialTerms);
  const ready = terms.offerEnabled && (terms.offerAll || terms.offerServices.length > 0);
  const submit = () =>
    request.mutate(
      {
        phone,
        terms: {
          offerEnabled: true,
          offerServices: terms.offerAll ? [] : terms.offerServices,
          offerAll: terms.offerAll,
          consume: false,
          expiresAt: expiryFromHours(terms.validityHours),
          offerExpiresAt: expiryFromHours(terms.offerHours ?? 0),
        },
      },
      { onSuccess: onSent },
    );
  return (
    <div className="space-y-5">
      <PairingTermsFields value={terms} onChange={setTerms} peerName={phone.nodeName || "O celular"} mobile />
      <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
        <Button variant="outline" onClick={onBack}>
          Voltar
        </Button>
        <Button disabled={!ready || request.isPending} onClick={submit}>
          {request.isPending ? "A enviar…" : "Enviar pedido"}
        </Button>
      </div>
    </div>
  );
}
