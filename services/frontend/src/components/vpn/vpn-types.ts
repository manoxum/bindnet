// Tipos da API /api/vpn (ver services/backend/internal/vpn e docs/SoT/vpn.md).
export type VpnMode = "direct" | "automatic" | "profile" | "server" | "countries" | "dynamic";

export interface VpnPolicy {
  mode: VpnMode;
  profileId?: string;
  serverId?: string;
  countries?: string[];
  /** Perfil dinâmico (mode "dynamic"). */
  dynamicId?: string;
}

export interface VpnWorker {
  id: string;
  slot: number;
  active: number;
  retiring: boolean;
  policy: VpnPolicy;
  ready: boolean;
  generation: number;
  exitIP: string;
  currentCountry: string;
  currentServerId: string;
  uptimeSeconds: number;
  error: string;
}

export interface VpnServer {
  id: string;
  provider: string;
  country: string;
  ip: string;
  protocol: string;
  port: string;
  speed: number;
  enabled: boolean;
  healthy: boolean;
  failures: number;
  error?: string;
  /** Um teste deste servidor está a correr / na fila (vpn-egress). */
  testing?: boolean;
  queued?: boolean;
}

export interface VpnProfile {
  id: string;
  name: string;
  country: string;
  provider: string;
  hasCredentials: boolean;
  /** Último teste de ligação real (ausente = nunca testado). */
  test?: { checkedAt: string; healthy: boolean; error?: string };
  testing?: boolean;
  queued?: boolean;
  /** Fim de validade da conta (ex.: Jantit); o perfil é removido sozinho depois. */
  expiresAt?: string;
}

export interface VpnProvider {
  id: string;
  name: string;
  enabled: boolean;
}

export interface VpnOverview {
  status: { workers: VpnWorker[]; maxWorkers: number; activeWorkers: number };
  providers: VpnProvider[];
  servers: VpnServer[];
  profiles: VpnProfile[];
  countries: { code: string }[];
}

export interface VpnSettings {
  enabled: boolean;
  defaultPolicy: VpnPolicy;
  dns: string;
}

export interface VpnClientState {
  mac: string;
  ip: string;
  source: "device" | "default" | "off";
  policy: VpnPolicy;
  slot: number;
  ready: boolean;
  exitIp?: string;
  country?: string;
  error?: string;
}

export interface VpnDevices {
  overrides: Record<string, VpnPolicy>;
  live: VpnClientState[] | null;
}

export const MODE_LABELS: Record<VpnMode, string> = {
  direct: "Sem VPN (direto)",
  automatic: "Automática",
  profile: "Perfil importado",
  server: "Servidor específico",
  countries: "Países",
  dynamic: "Perfil dinâmico",
};

export function describePolicy(policy: VpnPolicy | undefined, dynamic?: VpnDynamicProfile[]): string {
  if (!policy) return MODE_LABELS.direct;
  switch (policy.mode) {
    case "profile":
      return `Perfil ${policy.profileId ?? ""}`;
    case "server":
      return `Servidor ${policy.serverId ?? ""}`;
    case "dynamic":
      return `Perfil dinâmico: ${dynamic?.find((d) => d.id === policy.dynamicId)?.name ?? policy.dynamicId ?? ""}`;
    case "countries":
      return `Países: ${(policy.countries ?? []).join(", ")}`;
    default:
      return MODE_LABELS[policy.mode] ?? policy.mode;
  }
}

export interface VpnDiscoveryStep {
  id: string;
  state: "running" | "done" | "error";
  count: number;
  error?: string;
}

/** Descoberta de servidores em segundo plano (GET /api/vpn/discovery). */
export interface VpnDiscoveryJob {
  state: "idle" | "running" | "done" | "error";
  startedAt: string;
  finishedAt: string;
  steps: VpnDiscoveryStep[];
  servers: number;
  error?: string;
  /** Testes de servidores em segundo plano, a seguir à descoberta ou ao «Repetir». */
  tests?: VpnTestProgress;
}

export interface VpnTestProgress {
  running: boolean;
  batch: number;
  done: number;
  total: number;
}

/** Fonte de um perfil dinâmico: um país ou um perfil .ovpn; a posição é a prioridade. */
export interface VpnSource {
  kind: "country" | "profile";
  value: string;
}

export interface VpnDynamicProfile {
  id: string;
  name: string;
  sources: VpnSource[];
  /** Provedores públicos permitidos para as fontes de país (vazio = todos). */
  providers: string[];
}
