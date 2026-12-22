import { Badge } from "@/components/ui/badge";
import { cn } from "@/lib/utils";
import { pairingStatusLabel, pairingTone, type Pairing } from "@/lib/pairing";

export function PairingStatusBadge({ pairing }: { pairing: Pairing }) {
  return (
    <Badge variant="outline" className={cn("border", pairingTone(pairing))}>
      {pairingStatusLabel(pairing)}
    </Badge>
  );
}
