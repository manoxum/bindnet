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
