import { useId } from "react";
import { Label } from "@/components/ui/label";
import { SelectNative } from "@/components/ui/select-native";
import { expiryFromHours, formatExpiry, offerValidityOptions } from "@/lib/pairing";

/** null = manter a validade atual. */
export const offerExpiry = (hours: number | null, current?: string) => (hours === null ? current : expiryFromHours(hours));

// Validade da sessão de serviços, ao alterá-la num emparelhamento ativo.
export function OfferValidityField({ value, onChange, current }: { value: number | null; onChange: (value: number | null) => void; current?: string }) {
  const id = useId();
  return (
    <div className="mt-4 space-y-2">
      <Label htmlFor={id}>Os serviços valem por</Label>
      <SelectNative id={id} value={value ?? "keep"} onChange={(event) => onChange(event.target.value === "keep" ? null : Number(event.target.value))}>
        {current && <option value="keep">Manter (até {formatExpiry(current)})</option>}
        {offerValidityOptions.map(([hours, label]) => (
          <option key={hours} value={hours}>
            {label}
          </option>
        ))}
      </SelectNative>
    </div>
  );
}
