// Senhas de acesso centrais (/api/remote-control/passwords).
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api } from "@/lib/api";

export interface AccessPassword {
  id: string;
  name: string;
  screen: boolean;
  /** Ids dos emparelhamentos que a podem usar. */
  nodes: string[];
}

export interface PasswordInput {
  name: string;
  /** Vazia mantém a atual. */
  password: string;
  screen: boolean;
  nodes: string[];
}

const path = "/remote-control/passwords";

export function useAccessPasswords() {
  return useQuery<AccessPassword[]>({ queryKey: ["access-passwords"], queryFn: () => api.get<AccessPassword[]>(path), refetchInterval: 15000 });
}

export function useAccessPasswordMutations() {
  const queryClient = useQueryClient();
  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ["access-passwords"] });
    void queryClient.invalidateQueries({ queryKey: ["remote-control"] });
  };
  const failed = (title: string) => (error: Error) => toast.error(title, { description: error.message });
  const save = useMutation({
    mutationFn: ({ id, input }: { id?: string; input: PasswordInput }) =>
      id ? api.put<AccessPassword>(`${path}/${encodeURIComponent(id)}`, input) : api.post<AccessPassword>(path, input),
    onSuccess: () => toast.success("Senha guardada."),
    onError: failed("Senha não guardada"),
    onSettled: refresh,
  });
  const remove = useMutation({
    mutationFn: (id: string) => api.del(`${path}/${encodeURIComponent(id)}`),
    onSuccess: () => toast.success("Senha apagada."),
    onError: failed("Senha não apagada"),
    onSettled: refresh,
  });
  // As anteriores às senhas centrais são de um só nó.
  const removeLegacy = useMutation({
    mutationFn: (id: string) => api.put(`/remote-control/nodes/${encodeURIComponent(id)}/password`, { password: "", screen: false }),
    onSuccess: () => toast.success("Senha retirada."),
    onError: failed("Senha não retirada"),
    onSettled: refresh,
  });
  return { save, remove, removeLegacy };
}
