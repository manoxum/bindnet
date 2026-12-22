import { useEffect, useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api, ApiError } from "@/lib/api";
import type { QueryEntry, QueryLogConfig, QueryStats } from "@/components/dnslog/dnslog-types";

const MAX_ROWS = 500;

export interface QueryLogFilter {
  q: string;
  kind: string;
  client: string;
}

function queryString(filter: QueryLogFilter, after: number) {
  const params = new URLSearchParams({ after: String(after), limit: "200" });
  if (filter.q) params.set("q", filter.q);
  if (filter.kind) params.set("kind", filter.kind);
  if (filter.client) params.set("client", filter.client);
  return params.toString();
}

// Lista "ao vivo": busca as mais recentes e depois só as novas (after=id)
// a cada 2s, mantendo no máximo MAX_ROWS na memória do browser.
export function useLiveQueryLog(filter: QueryLogFilter, paused: boolean) {
  const [rows, setRows] = useState<QueryEntry[]>([]);
  const lastId = useRef(0);
  const { q, kind, client } = filter;

  useEffect(() => {
    setRows([]);
    lastId.current = 0;
  }, [q, kind, client]);

  useEffect(() => {
    if (paused) return;
    let cancelled = false;
    const poll = async () => {
      try {
        const fresh = await api.get<QueryEntry[]>(`/dns/query-log?${queryString({ q, kind, client }, lastId.current)}`);
        if (cancelled || fresh.length === 0) return;
        lastId.current = Math.max(lastId.current, fresh[0].id);
        setRows((current) => [...fresh, ...current].slice(0, MAX_ROWS));
      } catch {
        // Falha transitória: a próxima volta tenta de novo.
      }
    };
    void poll();
    const timer = window.setInterval(poll, 2000);
    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
  }, [q, kind, client, paused]);

  return rows;
}

export function useQueryLogAdmin() {
  const queryClient = useQueryClient();
  const config = useQuery<QueryLogConfig>({
    queryKey: ["dns", "query-log", "config"],
    queryFn: () => api.get<QueryLogConfig>("/dns/query-log/config"),
  });
  const stats = useQuery<QueryStats>({
    queryKey: ["dns", "query-log", "stats"],
    queryFn: () => api.get<QueryStats>("/dns/query-log/stats"),
    refetchInterval: 15_000,
  });
  const saveConfig = useMutation({
    mutationFn: (next: QueryLogConfig) => api.put<QueryLogConfig>("/dns/query-log/config", next),
    onSuccess: (saved) => {
      queryClient.setQueryData(["dns", "query-log", "config"], saved);
      toast.success(saved.enabled ? "Registo ligado (aplica em até 10s)." : "Registo desligado.");
    },
    onError: (error) => toast.error(error instanceof ApiError ? error.message : "Falha ao guardar"),
  });
  const clear = useMutation({
    mutationFn: () => api.del("/dns/query-log"),
    onSuccess: () => {
      toast.success("Registo apagado.");
      queryClient.invalidateQueries({ queryKey: ["dns", "query-log"] });
    },
  });
  return { config, stats, saveConfig, clear };
}
