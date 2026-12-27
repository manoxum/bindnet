import { useId } from "react";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { ControlTermsFields } from "@/components/displays/ControlTermsFields";
import type { ControlTerms, SessionKind } from "@/lib/remoteControl";

export const defaultControlTerms: ControlTerms = { mode: "send", minutes: 60, screen: false };
export const defaultTerms: Record<SessionKind, ControlTerms> = {
  control: defaultControlTerms,
  display: { mode: "send", minutes: 60, screen: true },
};

const texts: Record<SessionKind, { title: string; note: string }> = {
  control: { title: "Pedir também o controle remoto", note: "Rato e teclado partilhados." },
  display: { title: "Pedir também ecrã externo", note: "Um mostra uma extensão do ecrã do outro, sem o controlar." },
};

interface ControlRequestSectionProps {
  /** null = não pedir. */
  value: ControlTerms | null;
  onChange: (value: ControlTerms | null) => void;
  peerName: string;
  mobile?: boolean;
  kind?: SessionKind;
}

// Secção opcional dos diálogos de emparelhamento: pedir logo uma sessão.
export function ControlRequestSection({ value, onChange, peerName, mobile, kind = "control" }: ControlRequestSectionProps) {
  const id = useId();
  return (
    <div className="space-y-4 rounded-md border p-3">
      <div className="flex items-center justify-between gap-3">
        <div className="space-y-1">
          <Label htmlFor={id} className="leading-snug">{texts[kind].title}</Label>
          <p className="text-xs text-muted-foreground">
            {texts[kind].note} {mobile ? "No celular vale logo." : "É um acordo à parte, que o outro lado aceita ou recusa."}
          </p>
        </div>
        <Switch id={id} checked={!!value} onCheckedChange={(on) => onChange(on ? defaultTerms[kind] : null)} />
      </div>
      {value && <ControlTermsFields value={value} onChange={onChange} peerName={peerName} kind={kind} />}
    </div>
  );
}
