import { useMemo } from "react";
import { timezoneOptions } from "@/lib/timezones";

interface TimezoneSelectProps {
  id: string;
  value: string;
  onChange: (value: string) => void;
  disabled?: boolean;
}

export function TimezoneSelect({ id, value, onChange, disabled }: TimezoneSelectProps) {
  const options = useMemo(() => {
    const zones = timezoneOptions();
    return value && !zones.includes(value) ? [value, ...zones] : zones;
  }, [value]);
  return (
    <select
      id={id}
      className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
      value={value}
      disabled={disabled}
      onChange={(e) => onChange(e.target.value)}
    >
      {options.map((zone) => (
        <option key={zone} value={zone}>
          {zone}
        </option>
      ))}
    </select>
  );
}
