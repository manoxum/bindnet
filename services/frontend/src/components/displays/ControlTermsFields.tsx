import { useId } from "react";
import { Label } from "@/components/ui/label";
import { SelectNative } from "@/components/ui/select-native";
import { durationChoices, modeLabel } from "@/lib/controlText";
import type { ControlMode, ControlTerms, SessionKind } from "@/lib/remoteControl";

interface ControlTermsFieldsProps {
  value: ControlTerms;
  onChange: (value: ControlTerms) => void;
  peerName: string;
  /** Ao aceitar: o que o outro pediu, que só se pode estreitar. */
  asked?: ControlTerms;
  kind?: SessionKind;
}

const allModes: ControlMode[] = ["send", "receive", "both"];

// O que se acorda num controle remoto: sentido, validade e ver o ecrã. Serve o
// pedido, a aceitação e a secção opcional dos diálogos de emparelhamento.
export function ControlTermsFields({ value, onChange, peerName, asked, kind = "control" }: ControlTermsFieldsProps) {
  const id = useId();
  const set = (patch: Partial<ControlTerms>) => onChange({ ...value, ...patch });
  const modes = asked && asked.mode !== "both" ? [asked.mode] : allModes;

  return (
    <div className="space-y-4">
      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-2">
          <Label htmlFor={`${id}-mode`}>Sentido</Label>
          <SelectNative id={`${id}-mode`} value={value.mode} disabled={modes.length === 1} onChange={(event) => set({ mode: event.target.value as ControlMode })}>
            {modes.map((mode) => (
              <option key={mode} value={mode}>
                {modeLabel(mode, peerName, kind)}
              </option>
            ))}
          </SelectNative>
        </div>
        <div className="space-y-2">
          <Label htmlFor={`${id}-minutes`}>Duração</Label>
          <SelectNative id={`${id}-minutes`} value={value.minutes} onChange={(event) => set({ minutes: Number(event.target.value) })}>
            {durationChoices(asked).map(([minutes, label]) => (
              <option key={minutes} value={minutes}>
                {label}
              </option>
            ))}
          </SelectNative>
        </div>
      </div>
      {kind === "control" && (!asked || asked.screen) && (
        <label className="flex items-start gap-2.5 text-sm">
          <input type="checkbox" className="mt-1" checked={value.screen} onChange={(event) => set({ screen: event.target.checked })} />
          <span>
            Ver o ecrã e ouvir o som
            <span className="block text-xs text-muted-foreground">Quem controla também pode abrir o ecrã do outro numa janela.</span>
          </span>
        </label>
      )}
    </div>
  );
}
