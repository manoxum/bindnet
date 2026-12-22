import { Label } from "@/components/ui/label";
import { cn } from "@/lib/utils";
import { WEEKDAYS } from "@/components/filters/schedule-types";

interface ScheduleDaysPickerProps {
  value: number[];
  onChange: (days: number[]) => void;
}

export function ScheduleDaysPicker({ value, onChange }: ScheduleDaysPickerProps) {
  const toggle = (day: number) =>
    onChange(value.includes(day) ? value.filter((d) => d !== day) : [...value, day].sort((a, b) => a - b));

  return (
    <div className="space-y-2">
      <Label>Dias</Label>
      <div className="flex flex-wrap gap-1.5">
        {WEEKDAYS.map((day) => (
          <button
            key={day.value}
            type="button"
            aria-pressed={value.includes(day.value)}
            onClick={() => toggle(day.value)}
            className={cn(
              "h-9 w-12 rounded-md border text-sm transition-colors hover:bg-accent",
              value.includes(day.value) && "border-primary bg-primary text-primary-foreground hover:bg-primary/90",
            )}
          >
            {day.short}
          </button>
        ))}
      </div>
    </div>
  );
}
