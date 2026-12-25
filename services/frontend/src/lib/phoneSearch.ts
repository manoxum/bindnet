// Celulares com o app aberto na rede local, à espera de um computador
// (/api/mesh/mobile-phones): procurar e pedir o emparelhamento.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api } from "@/lib/api";
import type { Pairing, PairingTerms } from "@/lib/pairing";

export interface FoundPhone {
  address: string;
  fingerprint: string;
  nodeName: string;
}

export function usePhoneSearch() {
  return useQuery({
    queryKey: ["mesh", "phone-search"],
    queryFn: () => api.post<FoundPhone[]>("/mesh/mobile-phones/search", undefined, { timeoutMs: 30000 }),
    staleTime: 0,
    gcTime: 0,
    retry: false,
    refetchOnWindowFocus: false,
  });
}

export function useRequestPhone() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ phone, terms }: { phone: FoundPhone; terms: PairingTerms }) =>
      api.post<Pairing>("/mesh/mobile-phones", { address: phone.address, fingerprint: phone.fingerprint, ...terms }, { timeoutMs: 30000 }),
    onSuccess: () => {
      toast.success("Pedido enviado. Aceite-o no ecrã do celular.");
      queryClient.invalidateQueries({ queryKey: ["mesh", "pairings"] });
      queryClient.invalidateQueries({ queryKey: ["bindnets", "mesh"] });
    },
    onError: (error) => toast.error(error instanceof Error ? error.message : "Falha ao enviar o pedido"),
  });
}
