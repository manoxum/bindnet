import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api, ApiError } from "@/lib/api";

export interface HostFolders {
  available: boolean;
  /** Caminho da pasta no host (BINDNET_HOST_FILES_DIR). */
  root: string;
  /** Subpastas, relativas à raiz. */
  folders: string[];
}

// Pasta do host para onde as caixas de receção copiam os ficheiros recebidos.
export function useHostFolders() {
  const queryClient = useQueryClient();
  const folders = useQuery<HostFolders>({ queryKey: ["files", "host-folders"], queryFn: () => api.get("/files/host-folders") });
  const createFolder = useMutation({
    mutationFn: (path: string) => api.post<{ path: string }>("/files/host-folders", { path }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["files", "host-folders"] }),
    onError: (error) => toast.error(error instanceof ApiError ? error.message : "Falha ao criar a pasta"),
  });
  return { folders, createFolder };
}
