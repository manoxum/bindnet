// Exposição de serviços locais na malha Bindnet (/api/mesh/exposures).
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api, ApiError } from "@/lib/api";

export interface MeshExposure {
  fqdn: string;
  service: string;
  source: "manual" | "auto";
  /** Serviço do tipo zona: responde também em *.fqdn. */
  wildcard: boolean;
  createdAt: string;
}

export interface MeshExposureOverview {
  autoExpose: boolean;
  zones: string[];
  localTlds: string[];
  exposures: MeshExposure[];
}

export interface ReconcileResult {
  added: string[];
  removed: string[];
  skipped: string[];
}

const key = ["mesh", "exposures"];

function message(error: unknown, fallback: string) {
  return error instanceof ApiError || error instanceof Error ? error.message : fallback;
}

/** Nome sugerido: a parte antes do TLD local mais específico (admin.drcae.local.com → admin.drcae). */
export function suggestedName(service: string, localTlds: string[]) {
  const tld = [...localTlds].sort((a, b) => b.length - a.length).find((item) => service.endsWith(`.${item}`));
  if (tld) return service.slice(0, -(tld.length + 1));
  return service.split(".")[0] ?? "";
}

export function useMeshExposures() {
  return useQuery<MeshExposureOverview>({ queryKey: key, queryFn: () => api.get<MeshExposureOverview>("/mesh/exposures") });
}

export function useExposureMutations() {
  const queryClient = useQueryClient();
  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: key });
    queryClient.invalidateQueries({ queryKey: ["bindnets", "mesh"] });
  };

  const create = useMutation({
    mutationFn: (body: { service: string; name: string; zone: string }) => api.post<MeshExposure>("/mesh/exposures", body),
    onSuccess: (item) => {
      toast.success(`${item.service} exposto como ${item.fqdn}.`);
      refresh();
    },
    onError: (error) => toast.error(message(error, "Falha ao expor serviço")),
  });

  const remove = useMutation({
    mutationFn: (fqdn: string) => api.del(`/mesh/exposures/${encodeURIComponent(fqdn)}`),
    onSuccess: () => {
      toast.success("Exposição removida.");
      refresh();
    },
    onError: (error) => toast.error(message(error, "Falha ao remover exposição")),
  });

  const setAuto = useMutation({
    mutationFn: (enabled: boolean) => api.put<ReconcileResult>("/mesh/exposures/auto", { enabled }),
    onSuccess: (result, enabled) => {
      const summary = `${result.added.length} adicionada(s), ${result.removed.length} removida(s)`;
      toast.success(enabled ? `Exposição automática ligada: ${summary}.` : `Exposição automática desligada: ${summary}.`);
      if (result.skipped.length > 0) toast.warning(`${result.skipped.length} nome(s) ignorado(s) por conflito.`);
      refresh();
    },
    onError: (error) => {
      toast.error(message(error, "Falha ao mudar a exposição automática"));
      refresh();
    },
  });

  return { create, remove, setAuto };
}
