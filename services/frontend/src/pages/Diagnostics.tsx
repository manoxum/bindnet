import { useState } from "react";
import { CaptureCard } from "@/components/diagnostics/CaptureCard";
import { DiagnosticsDevicePicker, clientLabel } from "@/components/diagnostics/DiagnosticsDevicePicker";
import { ImpairmentCard } from "@/components/diagnostics/ImpairmentCard";
import type { HotspotClient } from "@/components/hotspot/HotspotClientsCard";
import { usePageHeader } from "@/hooks/usePageHeader";

export function DiagnosticsPage() {
  usePageHeader({
    title: "Diagnóstico",
    description: "Simular rede má e capturar pacotes de dispositivos do hotspot, para testar e depurar apps.",
  });
  const [client, setClient] = useState<HotspotClient | undefined>();

  return (
    <div className="space-y-6">
      <DiagnosticsDevicePicker value={client?.mac ?? ""} onChange={setClient} />
      {client ? (
        <ImpairmentCard mac={client.mac} />
      ) : (
        <p className="text-sm text-muted-foreground">Escolha um dispositivo para simular rede má.</p>
      )}
      <CaptureCard ip={client?.ip} label={client ? clientLabel(client) : undefined} />
    </div>
  );
}
