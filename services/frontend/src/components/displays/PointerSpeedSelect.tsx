import { Label } from "@/components/ui/label";
import { SelectNative } from "@/components/ui/select-native";
import type { ControlNode } from "@/lib/remoteControl";

const speeds = [50, 75, 100, 150, 200, 250, 300, 400];

interface PointerSpeedSelectProps {
  id: string;
  node: ControlNode;
  onChange: (speed: number) => void;
}

// Velocidade do ponteiro neste nó; 0 é a automática (mais rápida num celular).
export function PointerSpeedSelect({ id, node, onChange }: PointerSpeedSelectProps) {
  const current = node.pointerSpeed ?? 0;
  const values = current && !speeds.includes(current) ? [...speeds, current].sort((a, b) => a - b) : speeds;
  return (
    <div className="space-y-1.5">
      <Label htmlFor={id} className="text-xs">Velocidade do ponteiro</Label>
      <SelectNative id={id} value={current} onChange={(event) => onChange(Number(event.target.value))}>
        <option value={0}>Automática ({node.mobile ? 200 : 100} %)</option>
        {values.map((value) => (
          <option key={value} value={value}>{value} %</option>
        ))}
      </SelectNative>
    </div>
  );
}
