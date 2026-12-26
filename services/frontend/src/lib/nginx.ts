export interface NginxSite {
  name: string;
  enabled: boolean;
  serverNames: string[];
  /** "bindnet", "kaxafirme", "app:<id>" ou "" (criado à mão). */
  managedBy: string;
  size: number;
}

export interface NginxCheck {
  running: boolean;
  valid: boolean;
  output: string;
}

export function managedLabel(managedBy: string): string {
  if (managedBy === "bindnet") return "Bindnet";
  if (managedBy === "kaxafirme") return "KaxaFirme";
  if (managedBy.startsWith("app:")) return `Aplicação ${managedBy.slice(4)}`;
  return "Manual";
}

export type NginxSiteState = "all" | "enabled" | "disabled";

export interface NginxSiteFilters {
  query: string;
  state: NginxSiteState;
  /** Valor de managedBy ("" = manual); null = todas as origens. */
  origin: string | null;
}

// Minúsculas e sem acentos, para "aplicacao" encontrar "Aplicação". Também tira
// as barras invertidas, para "bnet.com" encontrar um server_name em regex.
function normalize(text: string): string {
  return text.normalize("NFD").replace(/[\u0300-\u036f\\]/g, "").toLowerCase();
}

// Cada palavra pesquisada tem de aparecer no nome, na origem ou num server_name.
export function filterSites(sites: NginxSite[], { query, state, origin }: NginxSiteFilters): NginxSite[] {
  const terms = normalize(query).split(/\s+/).filter(Boolean);
  return sites.filter((site) => {
    if (state !== "all" && site.enabled !== (state === "enabled")) return false;
    if (origin !== null && site.managedBy !== origin) return false;
    const text = normalize([site.name, managedLabel(site.managedBy), ...site.serverNames].join("\n"));
    return terms.every((term) => text.includes(term));
  });
}
