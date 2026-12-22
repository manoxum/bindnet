import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api, ApiError } from "@/lib/api";

export interface MonitorTarget {
  id: string;
  name: string;
  kind: "http" | "tcp";
  target: string;
  intervalSeconds: number;
  enabled: boolean;
  status: "up" | "down" | "unknown";
  lastError: string;
  latencyMs: number;
  checkedAt: string | null;
  changedAt: string | null;
}

export type MonitorTargetRequest = Pick<MonitorTarget, "name" | "kind" | "target" | "intervalSeconds" | "enabled">;

export interface MonitorEvent {
  targetId: string;
  at: string;
  status: string;
  error: string;
}

const errorMessage = (error: unknown) => (error instanceof ApiError ? error.message : "Falha no monitor");

export function useMonitor() {
  const queryClient = useQueryClient();
  const targets = useQuery<MonitorTarget[]>({
    queryKey: ["monitor", "targets"],
    queryFn: () => api.get<MonitorTarget[]>("/monitor/targets"),
    refetchInterval: 15_000,
  });
  const events = useQuery<MonitorEvent[]>({
    queryKey: ["monitor", "events"],
    queryFn: () => api.get<MonitorEvent[]>("/monitor/events"),
    refetchInterval: 30_000,
  });
  const invalidate = () => queryClient.invalidateQueries({ queryKey: ["monitor"] });
  const save = useMutation({
    mutationFn: ({ id, request }: { id?: string; request: MonitorTargetRequest }) =>
      id ? api.put(`/monitor/targets/${id}`, request) : api.post("/monitor/targets", request),
    onSuccess: () => {
      toast.success("Alvo guardado. A primeira verificação corre em até 15 s.");
      invalidate();
    },
    onError: (error) => toast.error(errorMessage(error)),
  });
  const remove = useMutation({
    mutationFn: (id: string) => api.del(`/monitor/targets/${id}`),
    onSuccess: invalidate,
    onError: (error) => toast.error(errorMessage(error)),
  });
  return { targets, events, save, remove };
}
