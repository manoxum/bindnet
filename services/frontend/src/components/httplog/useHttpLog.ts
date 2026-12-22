import { useEffect, useRef, useState } from "react";
import { api } from "@/lib/api";

export interface HttpRequest {
  time: string;
  client: string;
  scheme: string;
  host: string;
  method: string;
  uri: string;
  status: number;
  bytes: number;
  durationMs: number;
  upstreamMs: number;
  upstream: string;
  referer: string;
  userAgent: string;
}

export interface HttpLogFilter {
  host: string;
  q: string;
  status: string;
}

interface HttpLogPage {
  enabled: boolean;
  cursor: number;
  requests: HttpRequest[];
}

const MAX_ROWS = 500;

// Acompanha o log por cursor (offset no ficheiro): a cada 2 s pede só as
// linhas novas. Mudar o filtro recomeça do fim do ficheiro.
export function useHttpLog(filter: HttpLogFilter, paused: boolean) {
  const [rows, setRows] = useState<HttpRequest[]>([]);
  const [enabled, setEnabled] = useState<boolean | null>(null);
  const [error, setError] = useState<string | null>(null);
  const cursor = useRef(0);

  useEffect(() => {
    cursor.current = 0;
    setRows([]);
  }, [filter.host, filter.q, filter.status]);

  useEffect(() => {
    if (paused) return;
    let cancelled = false;
    const tick = async () => {
      const params = new URLSearchParams({ cursor: String(cursor.current), ...filter });
      try {
        const page = await api.get<HttpLogPage>(`/http-log?${params}`);
        if (cancelled) return;
        setEnabled(page.enabled);
        setError(null);
        cursor.current = page.cursor;
        if (page.requests.length > 0) setRows((current) => [...page.requests.reverse(), ...current].slice(0, MAX_ROWS));
      } catch (err) {
        if (!cancelled) setError(err instanceof Error ? err.message : "Falha ao ler o log");
      }
    };
    void tick();
    const timer = window.setInterval(tick, 2000);
    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
  }, [filter, paused]);

  return { rows, enabled, error, clearRows: () => setRows([]), setEnabled };
}
