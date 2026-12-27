import { useState } from "react";
import { ExternalLink, Plus } from "lucide-react";
import { Button, buttonVariants } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { MobileShareDialog } from "@/components/bindnets/MobileShareDialog";
import { ShareServicesDialog } from "@/components/bindnets/ShareServicesDialog";
import { useMobileServices } from "@/lib/mobileInvite";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { formatExpiry, usePairingMutations, type Pairing } from "@/lib/pairing";

function openUrl(name: string) {
  return /^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$/i.test(name) ? `https://${name}/` : null;
}

function ServiceList({ names, empty, open, reshare = [] }: { names: string[]; empty: string; open?: boolean; reshare?: string[] }) {
  if (names.length === 0) return <p className="text-sm text-muted-foreground">{empty}</p>;
  return (
    <div className="divide-y rounded-lg border">
      {names.map((name) => {
        const url = open ? openUrl(name) : null;
        return (
          <div key={name} className="flex items-center justify-between min-h-12 gap-3 px-3 py-1.5">
            <span className="min-w-0 flex-1 truncate font-mono text-sm">{name}</span>
            {reshare.includes(name) && <span className="shrink-0 text-xs text-muted-foreground">repartilhável</span>}
            {url && (
              <a href={url} target="_blank" rel="noopener noreferrer" className={buttonVariants({ variant: "outline", size: "sm" })}>
                <ExternalLink className="h-4 w-4" />
                Abrir
              </a>
            )}
          </div>
        );
      })}
    </div>
  );
}

// Serviços de um emparelhamento ativo: os que recebo do outro Bindnet e os
// meus que partilho com ele, com a opção de partilhar mais.
export function PairingServicesPanel({ pairing }: { pairing: Pairing }) {
  const [sharing, setSharing] = useState(false);
  const [ending, setEnding] = useState(false);
  const { updateOffer } = usePairingMutations();
  const name = pairing.peerName || "o outro Bindnet";
  const received = pairing.peerOfferEnabled ? pairing.peerOfferServices : [];
  const catalog = useMobileServices(!!pairing.offerAll);
  const own = pairing.offerAll ? (catalog.data ?? []).map((service) => service.name) : pairing.offerServices;
  const shared = pairing.offerEnabled ? own : [];

  return (
    <div className={`mb-4 grid grid-cols-1 gap-4 ${pairing.mobile ? "" : "lg:grid-cols-2"}`}>
      {!pairing.mobile && <Card>
        <CardHeader>
          <CardTitle>A receber ({received.length})</CardTitle>
          <CardDescription>Serviços de {name} que posso usar.</CardDescription>
        </CardHeader>
        <CardContent>
          <ServiceList names={received} reshare={pairing.peerOfferReshare} empty={`${name} não está a partilhar serviços comigo.`} open />
        </CardContent>
      </Card>}
      <Card>
        <CardHeader className="flex flex-row items-start justify-between gap-3 space-y-0">
          <div className="min-w-0 space-y-1">
            <CardTitle>A partilhar ({shared.length})</CardTitle>
            <CardDescription>{pairing.offerAll ? `${name} usa tudo o que este computador resolve, incluindo o que aparecer depois.` : `Serviços meus que ${name} pode usar.`}</CardDescription>
            {pairing.offerEnabled && pairing.offerExpiresAt && <p className="text-xs text-muted-foreground">Acaba em {formatExpiry(pairing.offerExpiresAt)}.</p>}
          </div>
          <Button size="sm" className="shrink-0" aria-label={pairing.mobile ? "Escolher serviços" : "Adicionar serviços"} onClick={() => setSharing(true)}>
            <Plus className="h-4 w-4" />
            <span className="hidden sm:inline">{pairing.mobile ? "Escolher serviços" : "Adicionar serviços"}</span>
          </Button>
        </CardHeader>
        <CardContent>
          <ServiceList names={shared} reshare={pairing.offerReshare} empty={`Não estou a partilhar serviços com ${name}.`} />
          {pairing.offerEnabled && (
            <Button size="sm" variant="outline" className="mt-3 text-destructive hover:text-destructive" onClick={() => setEnding(true)}>
              Terminar a sessão de serviços
            </Button>
          )}
          <ConfirmDialog
            open={ending}
            onOpenChange={setEnding}
            title="Terminar a sessão de serviços"
            description={`${name} deixa de usar os meus serviços. O emparelhamento, o ecrã externo e o controle remoto mantêm-se.`}
            confirmLabel="Terminar"
            variant="destructive"
            pending={updateOffer.isPending}
            onConfirm={() => updateOffer.mutate({ id: pairing.id, services: [], reshare: [], all: false }, { onSuccess: () => setEnding(false) })}
          />
        </CardContent>
      </Card>
      {sharing && !pairing.mobile && <ShareServicesDialog pairing={pairing} onClose={() => setSharing(false)} />}
      {sharing && pairing.mobile && <MobileShareDialog pairing={pairing} onClose={() => setSharing(false)} />}
    </div>
  );
}
