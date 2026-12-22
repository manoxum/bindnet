import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api, ApiError } from "@/lib/api";
import type { VpnDevices, VpnOverview, VpnSettings } from "@/components/vpn/vpn-types";

export const VPN_KEYS = {
  overview: ["vpn", "overview"],
  settings: ["vpn", "settings"],
  devices: ["vpn", "devices"],
};

export function useVpnOverview() {
  return useQuery<VpnOverview>({
    queryKey: VPN_KEYS.overview,
    queryFn: () => api.get<VpnOverview>("/vpn/overview"),
    refetchInterval: 10_000,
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
