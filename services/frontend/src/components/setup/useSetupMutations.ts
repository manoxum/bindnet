import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api, ApiError } from "@/lib/api";
import type { ConfigForm } from "@/components/hotspot/hotspot-schema";
import type { SetupSystemData } from "@/components/setup/SetupSystemStep";
import { browserTimezone } from "@/lib/timezones";

interface FinishSetupInput {
  hotspot?: ConfigForm;
  areas?: string[];
  dnsTlds?: string[];
  system?: SetupSystemData;
}

// Salva e aplica de uma vez só tudo que foi coletado ao longo do
// assistente (hotspot e/ou DNS, o que não foi pulado) - passos
// individuais nunca chamam PATCH/apply sozinhos, só este hook, disparado
// pelo clique explícito do operador no último passo.
export function useFinishSetup() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ hotspot, areas, dnsTlds, system }: FinishSetupInput) => {
      if (areas) await api.patch("/settings", { areas });
      if (hotspot) {
        await api.patch("/hotspot/config", hotspot);
        await api.post("/hotspot/apply");
      }
      const dnsChanges: Record<string, string> = {};
      if (dnsTlds) dnsChanges.DNS_LOCAL_TLDS = dnsTlds.join(",");
      if (system) {
        dnsChanges.DOMAINS = system.domains;
        dnsChanges.DISCOVER_NODE_NAME = system.nodeName;
      }
      if (Object.keys(dnsChanges).length > 0) {
        await api.patch("/dns/config", dnsChanges);
        await api.post("/dns/apply");
      }
      await api.post("/setup/complete", { timezone: system?.timezone ?? browserTimezone() });
    },
    // RequireAuth decide se redireciona pra /setup com base em
    // ["setup","status"] - o retorno aqui é essencial: sem esperar o
    // refetch terminar, o mutateAsync resolve com o cache ainda
    // desatualizado (hotspotConfigured antigo) e o RequireAuth que monta
    // na rota "/" manda de volta pro /setup antes do cache atualizar.
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["settings"] });
      await queryClient.invalidateQueries({ queryKey: ["setup", "status"] });
    },
  });
}

export function setupErrorMessage(error: unknown, fallback: string) {
  return error instanceof ApiError && error.message ? error.message : fallback;
}
