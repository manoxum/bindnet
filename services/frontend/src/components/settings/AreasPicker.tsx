import { Check } from "lucide-react";
import { areas, type AreaId } from "@/lib/areas";
import { cn } from "@/lib/utils";

interface AreasPickerProps {
  value: AreaId[];
  onChange: (next: AreaId[]) => void;
}

// Cartões selecionáveis com as áreas de trabalho do painel; usado no setup
// inicial e em Configurações.
export function AreasPicker({ value, onChange }: AreasPickerProps) {
  function toggle(id: AreaId) {
    onChange(value.includes(id) ? value.filter((area) => area !== id) : [...value, id]);
  }

  return (
    <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
      {areas.map((area) => {
        const selected = value.includes(area.id);
        return (
          <button
            key={area.id}
            type="button"
            aria-pressed={selected}
            onClick={() => toggle(area.id)}
            className={cn(
              "flex items-start gap-3 rounded-lg border p-3 text-left transition-colors hover:bg-muted/50",
              selected && "border-primary/50 bg-primary/5",
            )}
          >
            <span
              className={cn(
                "mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center rounded border",
                selected && "border-primary bg-primary text-primary-foreground",
              )}
            >
              {selected && <Check className="h-3.5 w-3.5" />}
            </span>
            <span className="min-w-0 space-y-0.5">
              <span className="block text-sm font-medium">{area.label}</span>
              <span className="block text-xs text-muted-foreground">{area.description}</span>
            </span>
          </button>
        );
      })}
    </div>
  );
}
