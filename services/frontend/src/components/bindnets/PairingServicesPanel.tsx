import { useState } from "react";
import { ExternalLink, Plus } from "lucide-react";
import { Button, buttonVariants } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { ShareServicesDialog } from "@/components/bindnets/ShareServicesDialog";
import type { Pairing } from "@/lib/pairing";

function openUrl(name: string) {
  return /^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$/i.test(name) ? `https://${name}/` : null;
}

function ServiceList({ names, empty, open, reshare = [] }: { names: string[]; empty: string; open?: boolean; reshare?: string[] }) {
  if (names.length === 0) return <p className="text-sm text-muted-foreground">{empty}</p>;
  return (
    <div className="divide-y rounded-md border">
      {names.map((name) => {
        const url = open ? openUrl(name) : null;
        return (
          <div key={name} className="flex items-center justify-between gap-3 p-3">
            <span className="min-w-0 truncate font-mono text-sm">{name}</span>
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
  const name = pairing.peerName || "o outro Bindnet";
  const received = pairing.peerOfferEnabled ? pairing.peerOfferServices : [];
  const shared = pairing.offerEnabled ? pairing.offerServices : [];

  return (
    <div className="mb-4 grid gap-4 lg:grid-cols-2">
      <Card>
        <CardHeader>
          <CardTitle className="text-base">A receber ({received.length})</CardTitle>
          <CardDescription>Serviços de {name} que posso usar.</CardDescription>
        </CardHeader>
        <CardContent>
          <ServiceList names={received} reshare={pairing.peerOfferReshare} empty={`${name} não está a partilhar serviços comigo.`} open />
        </CardContent>
      </Card>
      <Card>
        <CardHeader className="flex flex-row items-start justify-between gap-3 space-y-0">
          <div className="space-y-1.5">
            <CardTitle className="text-base">A partilhar ({shared.length})</CardTitle>
            <CardDescription>Serviços meus que {name} pode usar.</CardDescription>
          </div>
          <Button size="sm" onClick={() => setSharing(true)}>
            <Plus className="h-4 w-4" />
            <span className="hidden sm:inline">Adicionar serviços</span>
          </Button>
        </CardHeader>
        <CardContent>
          <ServiceList names={shared} reshare={pairing.offerReshare} empty={`Não estou a partilhar serviços com ${name}.`} />
        </CardContent>
      </Card>
      {sharing && <ShareServicesDialog pairing={pairing} onClose={() => setSharing(false)} />}
    </div>
  );
}
