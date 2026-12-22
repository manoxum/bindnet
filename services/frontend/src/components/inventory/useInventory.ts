import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api, ApiError } from "@/lib/api";

export interface LanDevice {
  mac: string;
  name: string;
  vendor: string;
  lastIp: string;
  lastInterface: string;
  firstSeenAt: string;
  lastSeenAt: string;
  online: boolean;
}

const KEY = ["inventory", "devices"];

function errorMessage(error: unknown, fallback: string) {
  return error instanceof ApiError && error.message ? error.message : fallback;
}

export function useInventory() {
  const queryClient = useQueryClient();
  const devices = useQuery<LanDevice[]>({
    queryKey: KEY,
    queryFn: () => api.get<LanDevice[]>("/inventory/devices"),
    refetchInterval: 30_000,
  });
  const invalidate = () => queryClient.invalidateQueries({ queryKey: KEY });

  const rename = useMutation({
    mutationFn: ({ mac, name }: { mac: string; name: string }) =>
      api.patch(`/inventory/devices/${encodeURIComponent(mac)}`, { name }),
    onSuccess: () => {
      toast.success("Nome guardado.");
      invalidate();
    },
    onError: (error) => toast.error(errorMessage(error, "Falha ao renomear")),
  });
  const wake = useMutation({
    mutationFn: (mac: string) => api.post(`/inventory/devices/${encodeURIComponent(mac)}/wake`),
    onSuccess: () => toast.success("Pacote Wake-on-LAN enviado."),
    onError: (error) => toast.error(errorMessage(error, "Falha ao enviar Wake-on-LAN")),
  });
  const remove = useMutation({
    mutationFn: (mac: string) => api.del(`/inventory/devices/${encodeURIComponent(mac)}`),
    onSuccess: invalidate,
    onError: (error) => toast.error(errorMessage(error, "Falha ao remover")),
  });

  return { devices, rename, wake, remove };
}
