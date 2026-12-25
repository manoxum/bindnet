import { Label } from "@/components/ui/label";
import { SelectNative } from "@/components/ui/select-native";
import { useHotspotProfiles } from "@/components/hotspot/useHotspotProfileQueries";
import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type { HotspotKnownDevice } from "@/components/hotspot/useHotspotQueries";

interface ScheduleTargetFieldsProps {
  targetType: "profile" | "device";
  targetId: string;
  onChange: (targetType: "profile" | "device", targetId: string) => void;
}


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
        <SelectNative
          id="schedule-target-type"
          value={targetType}
          onChange={(e) => onChange(e.target.value as "profile" | "device", "")}
        >
          <option value="profile">Perfil de dispositivos</option>
          <option value="device">Um dispositivo</option>
        </SelectNative>
      </div>
      <div className="space-y-2">
        <Label htmlFor="schedule-target">{targetType === "profile" ? "Perfil" : "Dispositivo"}</Label>
        <SelectNative
          id="schedule-target"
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
        </SelectNative>
      </div>
    </div>
  );
}
