import { SelectNative } from "@/components/ui/select-native";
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
    <SelectNative
      id={id}
      className="sm:max-w-sm"
      value={value}
      disabled={disabled}
      onChange={(e) => onChange(e.target.value)}
    >
      {options.map((zone) => (
        <option key={zone} value={zone}>
          {zone}
        </option>
      ))}
    </SelectNative>
  );
}
