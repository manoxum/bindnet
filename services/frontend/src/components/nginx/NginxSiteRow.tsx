import { ExternalLink } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { managedLabel, type NginxSite } from "@/lib/nginx";

interface NginxSiteRowProps {
  site: NginxSite;
  toggling: boolean;
  onToggle: () => void;
  onEdit: () => void;
  onRemove: () => void;
}

export function NginxSiteRow({ site, toggling, onToggle, onEdit, onRemove }: NginxSiteRowProps) {
  // Os blocos 80 e 443 repetem o server_name: mostra cada um só uma vez.
  const hosts = [...new Set(site.serverNames)];
  return (
    <div className="flex flex-col gap-3 rounded-lg border bg-card p-4 sm:flex-row sm:items-center">
      <div className="min-w-0 flex-1">
        <p className="font-medium [overflow-wrap:anywhere]">
          {site.name}
          <span className="ml-2 text-xs font-normal text-muted-foreground">{managedLabel(site.managedBy)}</span>
        </p>
        <div className="mt-1 flex flex-wrap gap-x-3 gap-y-1 text-xs text-muted-foreground">
          {hosts.length === 0 && <span>sem server_name</span>}
          {hosts.map((host) =>
            host.includes("*") || host.startsWith("~") || host === "_" ? (
              <span key={host} className="break-all font-mono">{host}</span>
            ) : (
              <a key={host} href={`https://${host}`} target="_blank" rel="noreferrer" className="inline-flex min-w-0 items-center gap-1 break-all py-0.5 font-mono hover:text-foreground hover:underline">
                {host} <ExternalLink className="h-3 w-3 shrink-0" />
              </a>
            ),
          )}
        </div>
      </div>
      <div className="flex shrink-0 items-center gap-2">
        <Switch
          id={`site-${site.name}`}
          checked={site.enabled}
          disabled={toggling}
          onCheckedChange={onToggle}
          className="mr-auto sm:mr-2"
          aria-label={site.enabled ? "Desativar site" : "Ativar site"}
        />
        <Button variant="outline" size="sm" onClick={onEdit}>
          Editar
        </Button>
        <Button variant="ghost" size="sm" disabled={site.enabled} onClick={onRemove}>
          Remover
        </Button>
      </div>
    </div>
  );
}
