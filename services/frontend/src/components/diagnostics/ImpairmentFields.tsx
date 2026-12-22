import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import type { Impairment } from "@/components/diagnostics/impairment-presets";

interface ImpairmentFieldsProps {
  value: Impairment;
  minutes: number;
  onChange: (value: Impairment) => void;
  onMinutesChange: (minutes: number) => void;
}

const fields: { key: keyof Omit<Impairment, "expiresAt">; label: string; step: number; max: number }[] = [
  { key: "delayMs", label: "Atraso (ms)", step: 10, max: 5000 },
  { key: "jitterMs", label: "Variação (ms)", step: 5, max: 2000 },
  { key: "lossPercent", label: "Perda (%)", step: 0.5, max: 100 },
  { key: "rateKbit", label: "Taxa máx. (kbit/s, 0 = sem)", step: 100, max: 1000000 },
];

export function ImpairmentFields({ value, minutes, onChange, onMinutesChange }: ImpairmentFieldsProps) {
  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
      {fields.map((field) => (
        <div key={field.key} className="space-y-2">
          <Label htmlFor={`impairment-${field.key}`}>{field.label}</Label>
          <Input
            id={`impairment-${field.key}`}
            type="number"
            min={0}
            max={field.max}
            step={field.step}
            value={value[field.key]}
            onChange={(e) => onChange({ ...value, [field.key]: Number(e.target.value) || 0 })}
          />
        </div>
      ))}
      <div className="space-y-2">
        <Label htmlFor="impairment-minutes">Duração (min)</Label>
        <Input
          id="impairment-minutes"
          type="number"
          min={1}
          max={1440}
          value={minutes}
          onChange={(e) => onMinutesChange(Math.min(1440, Math.max(1, Number(e.target.value) || 1)))}
        />
      </div>
    </div>
  );
}
