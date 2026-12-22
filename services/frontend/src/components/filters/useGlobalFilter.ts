import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api, ApiError } from "@/lib/api";
import type { ContentCategory } from "@/components/hotspot/hotspot-content-types";

export interface GlobalFilter {
  enabled: boolean;
  blockCategories: string[];
  blockDomains: string[];
  allowDomains: string[];
}

const KEY = ["dns", "global-filter"];

export function useGlobalFilter() {
  const queryClient = useQueryClient();
  const filter = useQuery<GlobalFilter>({ queryKey: KEY, queryFn: () => api.get<GlobalFilter>("/dns/global-filter") });
  const categories = useQuery<ContentCategory[]>({
    queryKey: ["hotspot", "content-categories"],
    queryFn: () => api.get<ContentCategory[]>("/hotspot/content-categories"),
  });
  const save = useMutation({
    mutationFn: (next: GlobalFilter) => api.put<GlobalFilter>("/dns/global-filter", next),
    onSuccess: (saved) => {
      queryClient.setQueryData(KEY, saved);
      toast.success("Filtro DNS guardado. O DNS aplica em poucos segundos.");
    },
    onError: (error) => toast.error(error instanceof ApiError ? error.message : "Falha ao guardar o filtro"),
  });
  return { filter, categories, save };
}

/** Uma entrada por linha (ou separada por vírgula/espaço) → lista. */
export function parseDomainList(text: string): string[] {
  return text
    .split(/[\s,]+/)
    .map((item) => item.trim())
    .filter(Boolean);
}
