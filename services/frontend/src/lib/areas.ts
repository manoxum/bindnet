// Áreas de trabalho do painel. O operador escolhe no setup quais quer usar
// e pode ativar as restantes em Configurações; o menu só mostra as
// funcionalidades das áreas ativas. Os IDs são os mesmos do backend
// (settings.KnownAreas).
export type AreaId = "network" | "content" | "dev" | "mesh" | "services";

export interface AreaInfo {
  id: AreaId;
  label: string;
  description: string;
}

export const areas: AreaInfo[] = [
  {
    id: "network",
    label: "Rede local",
    description: "Hotspot Wi-Fi, dispositivos, convidados, inventário, Wake-on-LAN e diagnóstico de rede.",
  },
  {
    id: "content",
    label: "DNS e conteúdo",
    description: "DNS split-horizon, bloqueio de anúncios, controlo parental e registo de consultas.",
  },
  {
    id: "dev",
    label: "Desenvolvimento",
    description: "Certificados, Nginx, túneis Pangolin, previews partilháveis e inspetor de pedidos HTTP.",
  },
  {
    id: "mesh",
    label: "Malha Bindnet",
    description: "Ligação e emparelhamento com outros servidores Bindnet.",
  },
  {
    id: "services",
    label: "Serviços",
    description: "Partilha de ficheiros, monitor de disponibilidade e integrações.",
  },
];

export const allAreaIds: AreaId[] = areas.map((area) => area.id);

/** Lista vazia vinda do backend significa "todas as áreas ativas". */
export function effectiveAreas(stored: string[] | undefined): AreaId[] {
  if (!stored || stored.length === 0) return allAreaIds;
  return allAreaIds.filter((id) => stored.includes(id));
}
