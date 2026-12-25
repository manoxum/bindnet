import { useState, useSyncExternalStore } from "react";
import { Copy, File as FileIcon, Folder, Globe, QrCode, Radio, X } from "lucide-react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { FileQrDialog } from "@/components/files/FileQrDialog";
import { useRelayShares } from "@/components/files/useRelayShares";
import { formatBytes } from "@/lib/format-bytes";
import { isLocalShare, isPersistedShare, needsPermission, relayVersion, subscribeRelay, type RelayShare } from "@/lib/relay";
import { portalUrl } from "@/lib/upload-file";

const linkOf = (share: RelayShare) => portalUrl(`/api/files/r/${share.token}`);

interface QrTarget {
  name: string;
  url: string;
  description: string;
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    toast.success("Link copiado.");
  } catch {
    toast.error("Não foi possível copiar; abra o QR e copie de lá.");
  }
}

// Partilhas por link em curso, servidas em fluxo a partir deste dispositivo.
export function RelayShareList() {
  const { shares, stop, setPublic, grant } = useRelayShares();
  useSyncExternalStore(subscribeRelay, relayVersion);
  const [qr, setQr] = useState<QrTarget | null>(null);
  const list = shares.data ?? [];
  return (
    <div className="space-y-3">
    {list.length === 0 && <p className="rounded-lg border border-dashed px-4 py-10 text-center text-sm text-muted-foreground">Nada em partilha neste momento.</p>}
      {list.map((item) => {
        const mine = isLocalShare(item.id);
        const live = item.online && mine;
        return (
          <div key={item.id} className="space-y-3 rounded-lg border bg-card p-4">
            <div className="flex flex-wrap items-center gap-3">
              <div className="rounded-md bg-muted p-2.5 text-muted-foreground">{item.kind === "folder" ? <Folder className="h-5 w-5" /> : <FileIcon className="h-5 w-5" />}</div>
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-medium" title={item.name}>{item.name}</p>
                <p className="flex flex-wrap items-center gap-x-2 text-xs text-muted-foreground">
                  <span>{item.kind === "folder" ? `${item.items} ficheiro(s) · ${formatBytes(item.sizeBytes)}` : formatBytes(item.sizeBytes)}</span>
                  <span>· {item.downloads} descarga(s)</span>
                  {item.active > 0 && (
                    <span className="flex items-center gap-1 text-primary">
                      <Radio className="h-3 w-3 animate-pulse" /> a enviar
                    </span>
                  )}
                  {!live && !needsPermission(item.id) && <Badge variant="outline">{mine ? "A reconectar…" : "Em espera: painel fechado"}</Badge>}
                  {mine && !isPersistedShare(item.id) && <Badge variant="outline">Temporária</Badge>}
                </p>
              </div>
              <div className="flex w-full shrink-0 justify-end gap-1 sm:w-auto">
                {needsPermission(item.id) && (
                  <Button size="sm" variant="outline" disabled={grant.isPending} onClick={() => grant.mutate(item.id)}>
                    Permitir leitura
                  </Button>
                )}
                <Button size="sm" variant="ghost" aria-label="Copiar link" onClick={() => copyText(linkOf(item))}>
                  <Copy className="h-4 w-4" />
                </Button>
                <Button size="sm" variant="ghost" aria-label="Link e QR" onClick={() => setQr({ name: item.name, url: linkOf(item), description: "Aponte a câmara de um dispositivo na mesma rede para abrir a partilha." })}>
                  <QrCode className="h-4 w-4" />
                </Button>
                <Button size="sm" variant="ghost" aria-label="Parar de partilhar" onClick={() => stop.mutate(item.id)}>
                  <X className="h-4 w-4" />
                </Button>
              </div>
            </div>
            <div className="flex flex-wrap items-center gap-x-4 gap-y-2 border-t pt-3 text-xs text-muted-foreground">
              <label className="flex items-center gap-2">
                <Switch aria-label="Link público" checked={item.publicLink} disabled={setPublic.isPending} onCheckedChange={(enabled) => setPublic.mutate({ id: item.id, enabled })} />
                <Globe className="h-3.5 w-3.5" /> Link público pela malha (Pangolin)
              </label>
              {item.publicLink && item.publicUrl && (
                <>
                  <Button size="sm" variant="outline" onClick={() => copyText(item.publicUrl!)}>
                    <Copy className="h-3.5 w-3.5" />
                    Copiar link público
                  </Button>
                  <Button size="sm" variant="outline" onClick={() => setQr({ name: item.name, url: item.publicUrl!, description: "Link público pelo gateway da malha (Pangolin): abre-se de qualquer rede." })}>
                    <QrCode className="h-3.5 w-3.5" />
                    QR público
                  </Button>
                </>
              )}
            </div>
          </div>
        );
      })}
      <FileQrDialog title={qr?.name ?? ""} description={qr?.description ?? ""} url={qr?.url ?? null} onClose={() => setQr(null)} />
    </div>
  );
}
