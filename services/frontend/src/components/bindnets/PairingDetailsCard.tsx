import { useState } from "react";
import { Handshake } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { ReinforceChannelDialog } from "@/components/bindnets/ReinforceChannelDialog";
import { PairingRequestDialog } from "@/components/bindnets/PairingRequestDialog";
import { PairingAcceptDialog } from "@/components/bindnets/PairingAcceptDialog";
import { PairingChannels } from "@/components/bindnets/PairingChannels";
import { PairingStatusBadge } from "@/components/bindnets/PairingStatusBadge";
import { formatSeen } from "@/lib/mesh";
import { directionText, formatExpiry, isOpenPairing, usePairingMutations, type Pairing } from "@/lib/pairing";

function Row({ label, value }: { label: string; value: string }) {
  return (
    <div className="grid gap-1 sm:grid-cols-[12rem_1fr]">
      <span className="text-xs text-muted-foreground">{label}</span>
      <span className="min-w-0 text-sm [overflow-wrap:anywhere]">{value}</span>
    </div>
  );
}

const endText: Record<string, [string, string]> = {
  pending_in: ["Recusar pedido", "O pedido é recusado e o outro Bindnet é avisado."],
  pending_out: ["Cancelar pedido", "O pedido deixa de valer e o outro Bindnet é avisado."],
  active: ["Revogar emparelhamento", "Deixa de valer já, deste lado: rotas, túneis e acessos param. O outro Bindnet é avisado."],
};

// Estado real de um emparelhamento e as ações que ele permite.
export function PairingDetailsCard({ pairing }: { pairing: Pairing }) {
  const { end, forget } = usePairingMutations();
  const [confirm, setConfirm] = useState(false);
  const [accepting, setAccepting] = useState(false);
  const [requesting, setRequesting] = useState(false);
  const [reinforcing, setReinforcing] = useState(false);
  const knownChannels = [...pairing.channels, ...pairing.manualChannels, pairing.peerGateway].filter((item): item is string => !!item);
  const name = pairing.peerName || "o outro Bindnet";
  const pending = pairing.status === "pending_in" || pairing.status === "pending_out";
  const [endLabel, endDescription] = endText[pairing.status] ?? ["", ""];

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex flex-wrap items-center gap-2">
          <Handshake className="h-4 w-4" />
          Emparelhamento
          <PairingStatusBadge pairing={pairing} />
        </CardTitle>
        <CardDescription>{pending ? "Ainda sem efeito: falta a decisão de um dos lados." : directionText(pairing)}</CardDescription>
      </CardHeader>
      <CardContent className="space-y-3">
        <Row label="Pedido" value={pairing.role === "issuer" ? `enviado por este Bindnet, ${formatSeen(pairing.createdAt)}` : `recebido de ${name}, ${formatSeen(pairing.createdAt)}`} />
        {!pending && (
          <>
            <Row label={`${name} pode usar`} value={pairing.offerEnabled ? pairing.offerAll ? "tudo o que este computador resolve" : pairing.offerServices.join(", ") : "nenhum serviço deste Bindnet"} />
            {!pairing.mobile && (
              <Row label={`Eu posso usar de ${name}`} value={pairing.peerOfferEnabled ? pairing.peerOfferServices.join(", ") : "nenhum serviço"} />
            )}
          </>
        )}
        <Row label="Validade (este lado)" value={formatExpiry(pairing.expiresAt)} />
        <Row label={`Validade (${name})`} value={formatExpiry(pairing.peerExpiresAt)} />
        {!pending && <Row label="Válido até" value={formatExpiry(pairing.effectiveExpiresAt)} />}
        {pairing.verificationCode && <Row label="Código de verificação" value={`${pairing.verificationCode} (tem de ser igual ${pairing.mobile ? "no app do celular" : `no painel de ${name}`})`} />}
        {!pairing.mobile && (
          <div className="grid gap-1 sm:grid-cols-[12rem_1fr]">
            <span className="text-xs text-muted-foreground">Canais</span>
            <PairingChannels pairing={pairing} />
          </div>
        )}
        <Row label="Último contacto" value={pairing.lastContactAt ? formatSeen(pairing.lastContactAt) : "nunca"} />
        {pairing.lastError && <Row label="Aviso" value={pairing.lastError} />}
        <div className="flex flex-wrap gap-2 border-t pt-4 sm:justify-end">
          {pairing.status === "pending_in" && <Button size="sm" onClick={() => setAccepting(true)}>Rever e aceitar</Button>}
          {pairing.status === "active" && !pairing.mobile && (
            <Button size="sm" variant="outline" onClick={() => setReinforcing(true)}>
              Reforçar canal
            </Button>
          )}
          {isOpenPairing(pairing) && (
            <Button size="sm" variant="outline" className="text-destructive hover:text-destructive" onClick={() => setConfirm(true)}>
              {endLabel}
            </Button>
          )}
          {!isOpenPairing(pairing) && knownChannels.length > 0 && (
            <Button size="sm" onClick={() => setRequesting(true)}>
              Pedir emparelhamento novamente
            </Button>
          )}
          {!isOpenPairing(pairing) && (
            <Button size="sm" variant="outline" disabled={forget.isPending} onClick={() => forget.mutate(pairing.id)}>
              Remover registo
            </Button>
          )}
        </div>
      </CardContent>
      <ConfirmDialog
        open={confirm}
        onOpenChange={setConfirm}
        title={endLabel}
        description={endDescription}
        confirmLabel={endLabel}
        variant="destructive"
        pending={end.isPending}
        onConfirm={() => end.mutate(pairing.id, { onSuccess: () => setConfirm(false) })}
      />
      {reinforcing && <ReinforceChannelDialog pairing={pairing} onClose={() => setReinforcing(false)} />}
      {requesting && (
        <PairingRequestDialog
          initialAddress={knownChannels[0]}
          channels={knownChannels}
          peerName={pairing.peerName}
          onClose={() => setRequesting(false)}
        />
      )}
      {accepting && <PairingAcceptDialog pairing={pairing} onClose={() => setAccepting(false)} />}
    </Card>
  );
}
