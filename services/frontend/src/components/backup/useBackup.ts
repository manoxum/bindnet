import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api, ApiError } from "@/lib/api";

export interface BackupConfig {
  scheduleEnabled: boolean;
  intervalHours: number;
  keepCount: number;
  passphraseSet: boolean;
  passphrase?: string;
  localEnabled: boolean;
  webdavUrl: string;
  webdavUser: string;
  webdavPasswordSet: boolean;
  webdavPassword?: string;
  gdriveClientId: string;
  gdriveClientSecretSet: boolean;
  gdriveClientSecret?: string;
  gdriveConnected: boolean;
  gdriveAccount: string;
  disconnectGdrive?: boolean;
  lastRunAt: string | null;
  lastError: string;
}

export interface LocalBackup {
  id: string;
  name: string;
  sizeBytes: number;
  createdAt: string;
}

export const backupError = (error: unknown) =>
  toast.error(error instanceof ApiError || error instanceof Error ? error.message : "Falha nas cópias de segurança");

// Descarrega uma resposta binária como ficheiro.
export async function downloadResponse(response: Response, fallbackName: string) {
  if (!response.ok) throw new Error((await response.text()).trim() || response.statusText);
  const disposition = response.headers.get("content-disposition") ?? "";
  const name = /filename="([^"]+)"/.exec(disposition)?.[1] ?? fallbackName;
  const url = URL.createObjectURL(await response.blob());
  const link = document.createElement("a");
  link.href = url;
  link.download = name;
  link.click();
  URL.revokeObjectURL(url);
}

export function useBackup() {
  const queryClient = useQueryClient();
  const config = useQuery<BackupConfig>({ queryKey: ["backup", "config"], queryFn: () => api.get("/backup/config") });
  const local = useQuery<LocalBackup[]>({ queryKey: ["backup", "local"], queryFn: () => api.get("/backup/local") });
  const invalidate = () => queryClient.invalidateQueries({ queryKey: ["backup"] });
  const save = useMutation({
    mutationFn: (next: BackupConfig) => api.put<BackupConfig>("/backup/config", next),
    onSuccess: () => {
      toast.success("Configuração das cópias guardada.");
      invalidate();
    },
    onError: backupError,
  });
  const runNow = useMutation({
    mutationFn: () => api.post("/backup/run", undefined, { timeoutMs: 300_000 }),
    onSuccess: () => toast.success("Cópia criada e enviada aos destinos."),
    onError: backupError,
    onSettled: invalidate,
  });
  return { config, local, save, runNow, invalidate };
}
