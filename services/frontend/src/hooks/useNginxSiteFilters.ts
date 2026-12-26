import { useCallback } from "react";
import { useSearchParams } from "react-router-dom";
import type { NginxSiteFilters, NginxSiteState } from "@/lib/nginx";

const PARAMS = { query: "q", state: "state", origin: "origin" } as const;
// "manual" na URL representa managedBy = "".
const MANUAL = "manual";

// Filtros da lista de sites guardados na query string, para sobreviverem ao
// recarregar da página.
export function useNginxSiteFilters() {
  const [params, setParams] = useSearchParams();
  const state = params.get(PARAMS.state);
  const origin = params.get(PARAMS.origin);
  const filters: NginxSiteFilters = {
    query: params.get(PARAMS.query) ?? "",
    state: state === "enabled" || state === "disabled" ? (state as NginxSiteState) : "all",
    origin: origin === null ? null : origin === MANUAL ? "" : origin,
  };

  const update = useCallback(
    (next: Partial<NginxSiteFilters>) => {
      setParams(
        (prev) => {
          const result = new URLSearchParams(prev);
          const write = (key: string, value: string | null) =>
            value === null ? result.delete(key) : result.set(key, value);
          if (next.query !== undefined) write(PARAMS.query, next.query || null);
          if (next.state !== undefined) write(PARAMS.state, next.state === "all" ? null : next.state);
          if (next.origin !== undefined) write(PARAMS.origin, next.origin === "" ? MANUAL : next.origin);
          return result;
        },
        { replace: true },
      );
    },
    [setParams],
  );

  const clear = useCallback(() => update({ query: "", state: "all", origin: null }), [update]);
  const active = filters.query !== "" || filters.state !== "all" || filters.origin !== null;

  return { filters, update, clear, active };
}
