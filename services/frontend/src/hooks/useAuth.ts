import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";

interface Session {
  username: string;
}

export function useSession() {
  return useQuery<Session>({
    queryKey: ["auth", "me"],
    queryFn: () => api.get<Session>("/auth/me"),
    retry: false,
  });
}

export function useLogin() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: { username: string; password: string }) => api.post("/auth/login", data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["auth", "me"] }),
  });
}

export function useLogout() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => api.post("/auth/logout"),
    // Não basta invalidar ["auth","me"]: com o 401 o TanStack mantém a última
    // sessão em `data`, o Login redireciona para "/" e o RequireAuth de volta
    // para "/login" — um ciclo que trava a página. Limpa todo o cache (dados
    // da sessão anterior) e recarrega já no login.
    onSuccess: async () => {
      await queryClient.cancelQueries();
      queryClient.clear();
      window.location.replace("/login");
    },
  });
}
