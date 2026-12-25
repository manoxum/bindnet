// VPN do servidor para um celular emparelhado (/api/mesh/pairings/{id}/vpn).
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import type { VpnPolicy } from "@/components/vpn/vpn-types";
import { api, ApiError } from "@/lib/api";

export interface MobileVpnGrant {
  pairingId: string;
  state: "none" | "requested" | "allowed" | "denied";
  /** Saída fixada pelo dono; null = o celular escolhe o país. */
  policy: VpnPolicy | null;
  country: string;
  requestedAt?: string;
  decidedAt?: string;
  connected: boolean;
}

const key = (id: string) => ["mesh", "mobile-vpn", id];

export function useMobileVpn(id: string) {
  return useQuery({
    queryKey: key(id),
    queryFn: () => api.get<MobileVpnGrant>(`/mesh/pairings/${id}/vpn`),
    refetchInterval: 5000,
  });
}

export function useDecideMobileVpn(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: { allow: boolean; policy: VpnPolicy | null }) => api.put<MobileVpnGrant>(`/mesh/pairings/${id}/vpn`, body),
    onSuccess: (grant) => {
      toast.success(grant.state === "allowed" ? "O celular pode usar a VPN deste servidor." : "A VPN deste servidor ficou fechada para o celular.");
      queryClient.setQueryData(key(id), grant);
    },
    onError: (error) => toast.error(error instanceof ApiError ? error.message : "Falha ao guardar a decisão"),
  });
}
