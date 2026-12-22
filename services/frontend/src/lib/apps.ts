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
}

export const appStatusLabel: Record<AppStatus, string> = {
  not_installed: "Sem deploy",
  available: "Com deploy, sem integração",
  integrated: "Integrada",
  pair_failed: "Domínio criado, token não entregue",
};
