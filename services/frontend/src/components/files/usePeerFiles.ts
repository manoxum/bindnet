import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api, ApiError } from "@/lib/api";
import type { SharedFile } from "@/components/files/useSharedFiles";

export interface FilePeer {
  id: string;
  name: string;
}

export interface ReceivedFile {
  id: string;
  pairingId: string;
  peerName: string;
  name: string;
  sizeBytes: number;
  state: "pending" | "accepted";
  createdAt: string;
}

const failed = (error: unknown) => toast.error(error instanceof ApiError ? error.message : "Falha na troca de ficheiros");

// Troca de ficheiros com os Bindnets emparelhados ativos (malha).
export function usePeerFiles(selectedPeer: string) {
  const queryClient = useQueryClient();
  const refresh = () => queryClient.invalidateQueries({ queryKey: ["files"] });
  const peers = useQuery<FilePeer[]>({ queryKey: ["files", "peers"], queryFn: () => api.get("/files/peers"), refetchInterval: 30_000 });
  const inbox = useQuery<ReceivedFile[]>({ queryKey: ["files", "inbox"], queryFn: () => api.get("/files/inbox"), refetchInterval: 10_000 });
  const shared = useQuery<SharedFile[]>({
    queryKey: ["files", "peer-shared", selectedPeer],
    queryFn: () => api.get(`/files/peers/${selectedPeer}/shared`),
    enabled: selectedPeer !== "",
    retry: false,
  });
  const send = useMutation({
    mutationFn: (v: { id: string; peer: string }) => api.post(`/files/item/${v.id}/send/${v.peer}`),
    onSuccess: () => toast.success("Ficheiro enviado: o outro Bindnet tem de o aceitar."),
    onError: failed,
  });
  const accept = useMutation({ mutationFn: (id: string) => api.post(`/files/inbox/${id}/accept`), onSuccess: refresh, onError: failed });
  const discard = useMutation({ mutationFn: (id: string) => api.del(`/files/inbox/${id}`), onSuccess: refresh, onError: failed });
  const fetchFile = useMutation({
    mutationFn: (v: { peer: string; id: string }) => api.post(`/files/peers/${v.peer}/shared/${v.id}/fetch`),
    onSuccess: () => {
      toast.success("Ficheiro guardado neste servidor.");
      refresh();
    },
    onError: failed,
  });
  return { peers, inbox, shared, send, accept, discard, fetchFile };
}
