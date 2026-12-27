import { MonitorUp, MousePointer2 } from "lucide-react";
import type { SessionKind } from "@/lib/remoteControl";
import { cn } from "@/lib/utils";

const choices = [
  { kind: "control" as const, Icon: MousePointer2, title: "Controle remoto", note: "O rato e o teclado passam para o outro nó." },
  { kind: "display" as const, Icon: MonitorUp, title: "Ecrã virtual", note: "O outro nó mostra uma extensão deste ecrã." },
];

export function ModeChoice({ value, onChange }: { value: SessionKind; onChange: (kind: SessionKind) => void }) {
  return (
    <fieldset className="grid gap-2 sm:grid-cols-2">
      <legend className="mb-2 text-sm font-medium">Modalidade</legend>
      {choices.map(({ kind, Icon, title, note }) => (
        <label
          key={kind}
          className={cn("flex cursor-pointer flex-col gap-1 rounded-lg border p-3 focus-within:ring-2 focus-within:ring-ring", value === kind && "border-primary bg-primary/10")}
        >
          <input type="radio" name="cell-mode" className="sr-only" checked={value === kind} onChange={() => onChange(kind)} />
          <span className="flex items-center gap-2 text-sm font-medium">
            <Icon aria-hidden className="h-4 w-4" />
            {title}
          </span>
          <span className="text-xs text-muted-foreground">{note}</span>
        </label>
      ))}
    </fieldset>
  );
}
