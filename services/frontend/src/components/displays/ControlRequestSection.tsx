import { useId } from "react";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { ControlTermsFields } from "@/components/displays/ControlTermsFields";
import type { ControlTerms } from "@/lib/remoteControl";

export const defaultControlTerms: ControlTerms = { mode: "send", minutes: 60, screen: false };

interface ControlRequestSectionProps {
  /** null = não pedir. */
  value: ControlTerms | null;
  onChange: (value: ControlTerms | null) => void;
  peerName: string;
  mobile?: boolean;
}

// Secção opcional dos diálogos de emparelhamento: pedir logo o controle remoto.
export function ControlRequestSection({ value, onChange, peerName, mobile }: ControlRequestSectionProps) {
  const id = useId();
  return (
    <div className="space-y-4 rounded-md border p-3">
      <div className="flex items-center justify-between gap-3">
        <div className="space-y-1">
          <Label htmlFor={id} className="leading-snug">Pedir também o controle remoto</Label>
          <p className="text-xs text-muted-foreground">
            Rato e teclado partilhados. {mobile ? "No celular vale logo." : "É um acordo à parte, que o outro lado aceita ou recusa."}
          </p>
        </div>
        <Switch id={id} checked={!!value} onCheckedChange={(on) => onChange(on ? defaultControlTerms : null)} />
      </div>
      {value && <ControlTermsFields value={value} onChange={onChange} peerName={peerName} />}
    </div>
  );
}
