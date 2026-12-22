import { Label } from "@/components/ui/label";
import { useHotspotProfiles } from "@/components/hotspot/useHotspotProfileQueries";
import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type { HotspotKnownDevice } from "@/components/hotspot/useHotspotQueries";

interface ScheduleTargetFieldsProps {
  targetType: "profile" | "device";
  targetId: string;
  onChange: (targetType: "profile" | "device", targetId: string) => void;
}

const selectClass = "h-10 w-full rounded-md border bg-background px-2 text-sm";

// Alvo do horário: um perfil inteiro (ex.: "Crianças") ou um dispositivo.
export function ScheduleTargetFields({ targetType, targetId, onChange }: ScheduleTargetFieldsProps) {
  const profiles = useHotspotProfiles();
  const knownDevices = useQuery<HotspotKnownDevice[]>({
    queryKey: ["hotspot", "devices", "known"],
    queryFn: () => api.get<HotspotKnownDevice[]>("/hotspot/devices/known"),
  });

  return (
    <div className="grid gap-4 sm:grid-cols-2">
      <div className="space-y-2">
        <Label htmlFor="schedule-target-type">Aplicar a</Label>
        <select
          id="schedule-target-type"
          className={selectClass}
          value={targetType}
          onChange={(e) => onChange(e.target.value as "profile" | "device", "")}
        >
          <option value="profile">Perfil de dispositivos</option>
          <option value="device">Um dispositivo</option>
        </select>
      </div>
      <div className="space-y-2">
        <Label htmlFor="schedule-target">{targetType === "profile" ? "Perfil" : "Dispositivo"}</Label>
        <select
          id="schedule-target"
          className={selectClass}
          value={targetId}
          onChange={(e) => onChange(targetType, e.target.value)}
        >
          <option value="">Escolha…</option>
          {targetType === "profile"
            ? (profiles.data ?? []).map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))
            : (knownDevices.data ?? []).map((d) => (
                <option key={d.mac} value={d.mac}>
                  {d.alias || d.deviceName || d.vendor || d.mac} ({d.mac})
                </option>
              ))}
        </select>
      </div>
    </div>
  );
}
