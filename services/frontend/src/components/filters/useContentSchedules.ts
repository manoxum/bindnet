import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api, ApiError } from "@/lib/api";
import type { ContentSchedule, ContentScheduleRequest } from "@/components/filters/schedule-types";

const KEY = ["hotspot", "content-schedules"];

export function useContentSchedules() {
  const queryClient = useQueryClient();
  const schedules = useQuery<ContentSchedule[]>({
    queryKey: KEY,
    queryFn: () => api.get<ContentSchedule[]>("/hotspot/content-schedules"),
    refetchInterval: 60_000,
  });
  const invalidate = () => {
    queryClient.invalidateQueries({ queryKey: KEY });
    queryClient.invalidateQueries({ queryKey: ["hotspot", "content"] });
  };
  const onError = (error: unknown) => toast.error(error instanceof ApiError ? error.message : "Falha ao guardar o horário");

  const save = useMutation({
    mutationFn: ({ id, request }: { id?: string; request: ContentScheduleRequest }) =>
      id ? api.put(`/hotspot/content-schedules/${id}`, request) : api.post("/hotspot/content-schedules", request),
    onSuccess: () => {
      toast.success("Horário guardado.");
      invalidate();
    },
    onError,
  });
  const remove = useMutation({
    mutationFn: (id: string) => api.del(`/hotspot/content-schedules/${id}`),
    onSuccess: invalidate,
    onError,
  });
  return { schedules, save, remove };
}
