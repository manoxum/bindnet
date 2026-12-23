import { useCallback } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api, ApiError } from "@/lib/api";
import { grantShare, startShare, stopShare, type RelayShare } from "@/lib/relay";
import { MAX_FOLDER_FILES, type ShareDraft } from "@/lib/pick-files";

export interface HistoryRow {
  id: string;
  direction: "sent" | "received";
  kind: "file" | "folder";
  name: string;
  sizeBytes: number;
  items: number;
  remote: string;
  bytes: number;
  status: "shared" | "completed" | "failed";
  origin: string;
  createdAt: string;
}

const failed = (error: unknown) => toast.error(error instanceof ApiError ? error.message : "Falha nos ficheiros");

// Partilhas ativas por relay do browser (em memória no backend) e o histórico.
export function useRelayShares() {
  const queryClient = useQueryClient();
  const shares = useQuery<RelayShare[]>({ queryKey: ["files", "relay"], queryFn: () => api.get("/files/relay/shares"), refetchInterval: 3_000 });
  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["files", "relay"] });
    queryClient.invalidateQueries({ queryKey: ["files", "history"] });
  };
  const share = useMutation({
    mutationFn: async (drafts: ShareDraft[]) => {
      for (const draft of drafts) await startShare(draft.name, draft.kind, draft.entries, draft.root);
    },
    onSuccess: refresh,
    onError: failed,
  });
  const stop = useMutation({ mutationFn: stopShare, onSuccess: refresh, onError: failed });
  const grant = useMutation({ mutationFn: grantShare, onSuccess: refresh, onError: failed });
  const setPublic = useMutation({
    mutationFn: (v: { id: string; enabled: boolean }) => api.post(`/files/relay/shares/${v.id}/public`, { enabled: v.enabled }),
    onSuccess: refresh,
    onError: failed,
  });
  return { shares, share, stop, setPublic, grant };
}

// Inicia partilhas a partir de rascunhos (largar, colar, escolher), recusando
// pastas demasiado grandes. Usado pela página (colar/largar em qualquer ponto)
// e pelo painel Enviar.
export function useShareStarter() {
  const { share } = useRelayShares();
  const { mutate } = share;
  const start = useCallback(
    (drafts: ShareDraft[]) => {
      const valid = drafts.filter((draft) => {
        if (draft.entries.length > MAX_FOLDER_FILES) {
          toast.error(`${draft.name}: mais de ${MAX_FOLDER_FILES} ficheiros.`);
          return false;
        }
        return true;
      });
      if (valid.length > 0) mutate(valid, { onSuccess: () => toast.success(valid.length === 1 ? `«${valid[0].name}» partilhado.` : `${valid.length} partilhas criadas.`) });
    },
    [mutate],
  );
  return { start, pending: share.isPending };
}

export function useFileHistory(direction: "sent" | "received") {
  const queryClient = useQueryClient();
  const history = useQuery<HistoryRow[]>({
    queryKey: ["files", "history", direction],
    queryFn: () => api.get(`/files/history?direction=${direction}`),
    refetchInterval: 5_000,
  });
  const clear = useMutation({
    mutationFn: () => api.del(`/files/history?direction=${direction}`),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["files", "history"] }),
    onError: failed,
  });
  return { history, clear };
}
