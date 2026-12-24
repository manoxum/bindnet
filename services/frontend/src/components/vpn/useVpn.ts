import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api, ApiError } from "@/lib/api";
import type { VpnDevices, VpnDiscoveryJob, VpnDynamicProfile, VpnOverview, VpnSettings } from "@/components/vpn/vpn-types";

export const VPN_KEYS = {
  overview: ["vpn", "overview"],
  settings: ["vpn", "settings"],
  devices: ["vpn", "devices"],
  discovery: ["vpn", "discovery"],
  dynamic: ["vpn", "dynamic-profiles"],
};

export function useVpnOverview() {
  return useQuery<VpnOverview>({
    queryKey: VPN_KEYS.overview,
    queryFn: () => api.get<VpnOverview>("/vpn/overview"),
    // Mais depressa enquanto há testes de ligação a correr (servidores ou perfis).
    refetchInterval: (query) => (query.state.data?.profiles?.some((p) => p.testing || p.queued) || query.state.data?.servers?.some((s) => s.testing || s.queued) ? 3_000 : 10_000),
  });
}

export function useVpnSettings() {
  return useQuery<VpnSettings>({ queryKey: VPN_KEYS.settings, queryFn: () => api.get<VpnSettings>("/vpn/settings") });
}

export function useVpnDevices() {
  return useQuery<VpnDevices>({
    queryKey: VPN_KEYS.devices,
    queryFn: () => api.get<VpnDevices>("/vpn/devices"),
    refetchInterval: 10_000,
  });
}

/** Mutação que avisa com toast e refaz as consultas indicadas. */
export function useVpnAction<T = void>(
  run: (input: T) => Promise<unknown>,
  successMessage: string,
  keys: readonly (readonly string[])[] = [VPN_KEYS.overview],
) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: run,
    onSuccess: () => {
      toast.success(successMessage);
      keys.forEach((key) => queryClient.invalidateQueries({ queryKey: [...key] }));
    },
    onError: (error: unknown) => toast.error(error instanceof ApiError ? error.message : "Falha na operação de VPN"),
  });
}

/**
 * Estado da descoberta (corre no vpn-egress, não no browser). Consulta a cada 2 s
 * enquanto corre; o painel flutuante usa a mesma consulta, por isso sobrevive à
 * mudança de página e ao recarregar.
 */
export function useVpnDiscovery() {
  return useQuery<VpnDiscoveryJob>({
    queryKey: VPN_KEYS.discovery,
    queryFn: () => api.get<VpnDiscoveryJob>("/vpn/discovery"),
    retry: false,
    refetchInterval: (query) => (query.state.data?.state === "running" || query.state.data?.tests?.running ? 2_000 : false),
  });
}

export function useVpnDynamicProfiles() {
  return useQuery<VpnDynamicProfile[]>({
    queryKey: VPN_KEYS.dynamic,
    queryFn: () => api.get<VpnDynamicProfile[]>("/vpn/dynamic-profiles"),
  });
}
