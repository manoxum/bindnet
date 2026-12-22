export type QueryKind = "local" | "mesh" | "public" | "blocked" | "nxdomain";

export interface QueryEntry {
  id: number;
  at: string;
  clientIp: string;
  view: string;
  name: string;
  qtype: string;
  rcode: string;
  kind: QueryKind;
  durationMs: number;
}

export interface QueryLogConfig {
  enabled: boolean;
  retentionHours: number;
}

export interface QueryCount {
  key: string;
  count: number;
}

export interface QueryStats {
  total: number;
  blocked: number;
  byKind: QueryCount[];
  topDomains: QueryCount[];
  topBlocked: QueryCount[];
  topClients: QueryCount[];
}

export const KIND_LABELS: Record<QueryKind, string> = {
  local: "Local",
  mesh: "Malha",
  public: "Público",
  blocked: "Bloqueado",
  nxdomain: "Inexistente",
};

export const VIEW_LABELS: Record<string, string> = {
  host: "Servidor",
  container: "Container",
  lan: "LAN",
  hotspot: "Hotspot",
};
