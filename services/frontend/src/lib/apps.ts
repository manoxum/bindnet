import { ApiError } from "@/lib/api";

export type AppStatus = "not_installed" | "available" | "integrated" | "pair_failed";

export interface CompatibleApp {
  id: string;
  name: string;
  description: string;
  repository: string;
  subdomain: string;
  usesToken: boolean;
  status: AppStatus;
  container?: string;
  project?: string;
  running: boolean;
  domain?: string;
  url?: string;
  lastError?: string;
  integratedAt?: string;
  replacedSites?: string[];
}

// Site do nginx que já serve o domínio da aplicação (ex.: integração manual).
export interface ConflictSite {
  name: string;
  serverNames: string[];
  managedBy: string;
}

export interface AppConflict {
  domain: string;
  sites: ConflictSite[];
}

// O backend responde 409 com {error, domain, sites} quando outro site já
// serve o domínio; devolve null para qualquer outro erro.
export function parseConflict(error: unknown): AppConflict | null {
  if (!(error instanceof ApiError) || error.status !== 409) return null;
  try {
    const body = JSON.parse(error.message) as Partial<AppConflict>;
    return body.domain && Array.isArray(body.sites) ? { domain: body.domain, sites: body.sites } : null;
  } catch {
    return null;
  }
}

export const appStatusLabel: Record<AppStatus, string> = {
  not_installed: "Sem deploy",
  available: "Com deploy, sem integração",
  integrated: "Integrada",
  pair_failed: "Domínio criado, token não entregue",
};
