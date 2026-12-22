import { useQuery } from "@tanstack/react-query";
import { Label } from "@/components/ui/label";
import { api } from "@/lib/api";
import type { HotspotClient } from "@/components/hotspot/HotspotClientsCard";

interface DiagnosticsDevicePickerProps {
  value: string;
  onChange: (client: HotspotClient | undefined) => void;
}

/** Nome legível de um cliente do hotspot. */
export function clientLabel(client: HotspotClient) {
  return client.alias || client.hostname || client.vendor || client.mac;
}

// Só clientes ligados agora ao hotspot: a simulação e a captura precisam do
// IP atual do dispositivo.
export function DiagnosticsDevicePicker({ value, onChange }: DiagnosticsDevicePickerProps) {
  const clients = useQuery<HotspotClient[]>({
    queryKey: ["hotspot", "clients"],
    queryFn: () => api.get<HotspotClient[]>("/hotspot/clients"),
    refetchInterval: 10_000,
  });

  return (
    <div className="space-y-2">
      <Label htmlFor="diagnostics-device">Dispositivo do hotspot</Label>
      <select
        id="diagnostics-device"
        className="h-10 w-full rounded-md border bg-background px-2 text-sm sm:max-w-md"
        value={value}
        onChange={(e) => onChange((clients.data ?? []).find((c) => c.mac === e.target.value))}
      >
        <option value="">{clients.isError ? "Hotspot desligado" : "Escolha um dispositivo ligado…"}</option>
        {(clients.data ?? []).map((client) => (
          <option key={client.mac} value={client.mac}>
            {clientLabel(client)} — {client.ip} ({client.mac})
          </option>
        ))}
      </select>
    </div>
  );
}
