import { useState } from "react";
import { ShieldCheck } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { SelectNative } from "@/components/ui/select-native";
import { PolicyFields } from "@/components/vpn/PolicyFields";
import { useVpnOverview } from "@/components/vpn/useVpn";
import type { VpnPolicy } from "@/components/vpn/vpn-types";
import { formatSeen } from "@/lib/mesh";
import { useDecideMobileVpn, useMobileVpn, type MobileVpnGrant } from "@/lib/mobileVpn";
import type { Pairing } from "@/lib/pairing";

function stateText(grant: MobileVpnGrant, name: string) {
  switch (grant.state) {
    case "requested":
      return `${name} pediu para usar a internet pela VPN deste servidor${grant.requestedAt ? `, ${formatSeen(grant.requestedAt)}` : ""}.`;
    case "allowed":
      return grant.connected ? `${name} está agora a usar a VPN deste servidor.` : `${name} pode ligar a VPN deste servidor quando quiser.`;
    case "denied":
      return `${name} não pode usar a VPN deste servidor.`;
    default:
      return `${name} ainda não pediu a VPN deste servidor. Pode permitir já.`;
  }
}

// Decisão do dono sobre a VPN de um celular: permitir (deixando-o escolher o
// país ou fixando a saída) ou não.
export function MobileVpnCard({ pairing }: { pairing: Pairing }) {
  const grant = useMobileVpn(pairing.id);
  const overview = useVpnOverview();
  const decide = useDecideMobileVpn(pairing.id);
  const [draft, setDraft] = useState<VpnPolicy | null | undefined>();
  if (!grant.data) return null;

  const saved = grant.data.policy;
  const policy = draft === undefined ? saved : draft;
  const allowed = grant.data.state === "allowed";
  const changed = draft !== undefined && JSON.stringify(draft) !== JSON.stringify(saved);

  return (
    <Card className={grant.data.state === "requested" ? "border-amber-500/40" : undefined}>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <ShieldCheck className="h-4 w-4" />
          VPN do celular
        </CardTitle>
        <CardDescription>{stateText(grant.data, pairing.peerName || "O celular")}</CardDescription>
      </CardHeader>
      <CardContent className="space-y-3">
        <SelectNative
          aria-label="Quem escolhe a saída"
          value={policy ? "fixed" : "phone"}
          onChange={(event) => setDraft(event.target.value === "phone" ? null : { mode: "automatic" })}
        >
          <option value="phone">O celular escolhe o país</option>
          <option value="fixed">Eu fixo a saída</option>
        </SelectNative>
        {policy && <PolicyFields value={policy} overview={overview.data} onChange={setDraft} allowDirect={false} />}
        <div className="flex flex-wrap justify-end gap-2">
          {grant.data.state !== "denied" && grant.data.state !== "none" && (
            <Button size="sm" variant="outline" disabled={decide.isPending} onClick={() => decide.mutate({ allow: false, policy: null })}>
              {allowed ? "Retirar" : "Recusar"}
            </Button>
          )}
          {(!allowed || changed) && (
            <Button
              size="sm"
              disabled={decide.isPending}
              onClick={() => decide.mutate({ allow: true, policy }, { onSuccess: () => setDraft(undefined) })}
            >
              {allowed ? "Guardar" : "Permitir"}
            </Button>
          )}
        </div>
      </CardContent>
    </Card>
  );
}
