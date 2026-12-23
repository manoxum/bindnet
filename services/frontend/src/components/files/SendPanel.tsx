import { useRef, useState, useSyncExternalStore } from "react";
import { Copy, File as FileIcon, FileUp, Folder, FolderUp, Globe, QrCode, Radio, UploadCloud, X } from "lucide-react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { FileHistoryList } from "@/components/files/FileHistoryList";
import { FileQrDialog } from "@/components/files/FileQrDialog";
import { FolderPickerDialog } from "@/components/files/FolderPickerDialog";
import { useRelayShares, useShareStarter } from "@/components/files/useRelayShares";
import { formatBytes } from "@/lib/format-bytes";
import { canPickByHandle, draftsFromDataTransfer, draftsFromFileList, pickFilesByHandle, pickFolderByHandle } from "@/lib/pick-files";
import { isLocalShare, isPersistedShare, needsPermission, relayVersion, subscribeRelay, type RelayShare } from "@/lib/relay";
import { portalUrl } from "@/lib/upload-file";
import { cn } from "@/lib/utils";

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

// Enviar: largar, colar ou escolher ficheiros e pastas. Nada é copiado para o
// Bindnet: o link serve os bytes em fluxo, diretamente deste dispositivo.
export function SendPanel() {
  const { shares, stop, setPublic, grant } = useRelayShares();
  useSyncExternalStore(subscribeRelay, relayVersion);
  const { start, pending } = useShareStarter();
  const [over, setOver] = useState(false);
  const [qr, setQr] = useState<QrTarget | null>(null);
  const [folderDialog, setFolderDialog] = useState(false);
  const files = useRef<HTMLInputElement>(null);
  const folder = useRef<HTMLInputElement>(null);

  // Chromium: seletores por handle (sem o aviso de «upload»); outros: <input>.
  const choose = async (kind: "files" | "folder") => {
    if (!canPickByHandle()) {
      (kind === "files" ? files : folder).current?.click();
      return;
    }
    try {
      const drafts = await (kind === "files" ? pickFilesByHandle() : pickFolderByHandle());
      if (drafts === null) return;
      if (drafts.length === 0) toast.error("A pasta escolhida não tem ficheiros.");
      else start(drafts);
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Não foi possível abrir o seletor.");
    }
  };

  const list = shares.data ?? [];
  return (
    <div className="space-y-6">
      <div
        role="button"
        tabIndex={0}
        aria-label="Largar, colar ou escolher ficheiros para partilhar"
        onClick={() => choose("files")}
        onKeyDown={(event) => (event.key === "Enter" || event.key === " ") && choose("files")}
        onDragOver={(event) => {
          event.preventDefault();
          setOver(true);
        }}
        onDragLeave={() => setOver(false)}
        onDrop={async (event) => {
          event.preventDefault();
          event.stopPropagation();
          setOver(false);
          start(await draftsFromDataTransfer(event.dataTransfer));
        }}
        className={cn(
          "group relative flex cursor-pointer flex-col items-center gap-4 overflow-hidden rounded-2xl border-2 border-dashed px-6 py-14 text-center transition-all duration-300 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40",
          over ? "scale-[1.01] border-primary bg-primary/10" : "border-border bg-gradient-to-b from-muted/40 to-transparent hover:border-primary/60",
        )}
      >
        <div className={cn("rounded-2xl bg-primary/10 p-4 text-primary transition-transform duration-300 group-hover:-translate-y-1", over && "-translate-y-2 scale-110")}>
          <UploadCloud className="h-9 w-9" />
        </div>
        <div className="space-y-1.5">
          <p className="text-lg font-semibold tracking-tight">{pending ? "A preparar…" : "Largue ficheiros ou pastas aqui"}</p>
          <p className="mx-auto max-w-md text-sm text-muted-foreground">
            Cole com Ctrl+V ou clique para escolher. Nada é carregado para o servidor: o Bindnet lê do disco quando alguém abre o link. As partilhas sobrevivem a recarregar a página; com o painel fechado ficam em espera.
          </p>
        </div>
        <div className="flex flex-wrap justify-center gap-2" onClick={(event) => event.stopPropagation()}>
          <Button variant="outline" onClick={() => choose("files")}>
            <FileUp className="h-4 w-4" />
            Ficheiros
          </Button>
          <Button variant="outline" onClick={() => setFolderDialog(true)}>
            <FolderUp className="h-4 w-4" />
            Pasta
          </Button>
        </div>
      </div>
      <input
        ref={files}
        type="file"
        multiple
        className="hidden"
        onChange={(event) => {
          start(draftsFromFileList(event.target.files, false));
          event.target.value = "";
        }}
      />
      <input
        ref={folder}
        type="file"
        multiple
        className="hidden"
        // @ts-expect-error atributo não padrão suportado por todos os browsers modernos
        webkitdirectory=""
        onChange={(event) => {
          start(draftsFromFileList(event.target.files, true));
          event.target.value = "";
        }}
      />

      <Tabs defaultValue="active">
        <TabsList>
          <TabsTrigger value="active">
            Partilhas ativas
            {list.length > 0 && <Badge variant="secondary">{list.length}</Badge>}
          </TabsTrigger>
          <TabsTrigger value="history">Histórico</TabsTrigger>
        </TabsList>
        <TabsContent value="active" className="space-y-3">
          {list.length === 0 && <p className="rounded-xl border border-dashed py-10 text-center text-sm text-muted-foreground">Nada em partilha neste momento.</p>}
          {list.map((item) => {
            const mine = isLocalShare(item.id);
            const live = item.online && mine;
            return (
              <div key={item.id} className="space-y-3 rounded-xl border bg-card p-4 shadow-soft transition-colors hover:border-primary/40">
                <div className="flex items-center gap-3">
                  <div className="rounded-xl bg-primary/10 p-2.5 text-primary">{item.kind === "folder" ? <Folder className="h-5 w-5" /> : <FileIcon className="h-5 w-5" />}</div>
                  <div className="min-w-0 flex-1">
                    <p className="truncate text-sm font-semibold">{item.name}</p>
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
                  <div className="flex shrink-0 gap-1">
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
        </TabsContent>
        <TabsContent value="history">
          <FileHistoryList direction="sent" />
        </TabsContent>
      </Tabs>
      <FolderPickerDialog open={folderDialog} onOpenChange={setFolderDialog} onChoose={() => choose("folder")} onDrafts={start} />
      <FileQrDialog title={qr?.name ?? ""} description={qr?.description ?? ""} url={qr?.url ?? null} onClose={() => setQr(null)} />
    </div>
  );
}
