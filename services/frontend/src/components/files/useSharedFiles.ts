import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api, ApiError } from "@/lib/api";

export interface SharedFile {
  id: string;
  name: string;
  sizeBytes: number;
  contentType: string;
  shareToken: string;
  boxId?: string;
  downloads: number;
  createdAt: string;
  peerVisible?: boolean;
  publicLink?: boolean;
  publicUrl?: string;
}

export interface DropBox {
  id: string;
  name: string;
  expiresAt: string;
  files: number;
  publicLink?: boolean;
  publicUrl?: string;
  /** Pasta do host de destino: "" = só no painel, "." = a raiz. */
  hostFolder?: string;
}

const failed = (error: unknown) => toast.error(error instanceof ApiError ? error.message : "Falha nos ficheiros");

export function useSharedFiles() {
  const queryClient = useQueryClient();
  const files = useQuery<SharedFile[]>({ queryKey: ["files"], queryFn: () => api.get("/files"), refetchInterval: 10_000 });
  const boxes = useQuery<DropBox[]>({ queryKey: ["files", "boxes"], queryFn: () => api.get("/files/boxes"), refetchInterval: 10_000 });
  const invalidate = () => queryClient.invalidateQueries({ queryKey: ["files"] });
  const remove = useMutation({ mutationFn: (id: string) => api.del(`/files/item/${id}`), onSuccess: invalidate, onError: failed });
  const rotate = useMutation({
    mutationFn: (id: string) => api.post(`/files/item/${id}/rotate`),
    onSuccess: () => {
      toast.success("Link novo gerado; o anterior deixou de funcionar.");
      invalidate();
    },
    onError: failed,
  });
  const createBox = useMutation({
    mutationFn: (request: { name: string; hours: number; publicLink?: boolean; hostFolder?: string }) => api.post<DropBox>("/files/boxes", request),
    onSuccess: invalidate,
    onError: failed,
  });
  const closeBox = useMutation({ mutationFn: (id: string) => api.del(`/files/boxes/${id}`), onSuccess: invalidate, onError: failed });
  const setPublic = useMutation({
    mutationFn: (v: { id: string; enabled: boolean }) => api.post(`/files/item/${v.id}/public`, { enabled: v.enabled }),
    onSuccess: invalidate,
    onError: failed,
  });
  const setBoxPublic = useMutation({
    mutationFn: (v: { id: string; enabled: boolean }) => api.post(`/files/boxes/${v.id}/public`, { enabled: v.enabled }),
    onSuccess: invalidate,
    onError: failed,
  });
  const setPeerVisible = useMutation({
    mutationFn: (v: { id: string; visible: boolean }) => api.post(`/files/item/${v.id}/peer-visible`, { visible: v.visible }),
    onSuccess: invalidate,
    onError: failed,
  });
  return { files, boxes, invalidate, remove, rotate, createBox, closeBox, setPublic, setBoxPublic, setPeerVisible };
}
