import { useRef, useState } from "react";
import { FileUp, FolderUp, Link2, UploadCloud } from "lucide-react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { DevicePicker } from "@/components/files/DevicePicker";
import { DirectSendList } from "@/components/files/DirectSendList";
import { FileHistoryList } from "@/components/files/FileHistoryList";
import { FolderPickerDialog } from "@/components/files/FolderPickerDialog";
import { RelayShareList } from "@/components/files/RelayShareList";
import type { useDirectSend } from "@/components/files/useDirectSend";
import type { FilePeer } from "@/components/files/usePeerFiles";
import { useRelayShares } from "@/components/files/useRelayShares";
import { canPickByHandle, draftsFromDataTransfer, draftsFromFileList, pickFilesByHandle, pickFolderByHandle, type ShareDraft } from "@/lib/pick-files";
import { cn } from "@/lib/utils";

interface SendPanelProps {
  peers: FilePeer[];
  /** null: partilhar por link ou QR. */
  target: FilePeer | null;
  onTarget: (peer: FilePeer | null) => void;
  onDrafts: (drafts: ShareDraft[]) => void;
  pending: boolean;
  direct: ReturnType<typeof useDirectSend>;
}

// Enviar: escolhe-se o destino e larga-se, cola-se ou escolhe-se o que enviar.
// Por link nada é copiado para o Bindnet; a um dispositivo da malha vai direto.
export function SendPanel({ peers, target, onTarget, onDrafts, pending, direct }: SendPanelProps) {
  const { shares } = useRelayShares();
  const [over, setOver] = useState(false);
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
      else onDrafts(drafts);
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Não foi possível abrir o seletor.");
    }
  };

  const active = shares.data?.length ?? 0;
  return (
    <div className="space-y-6">
      <DevicePicker label="Destino" general={{ icon: Link2, name: "Link ou QR", note: "Qualquer pessoa" }} peers={peers} value={target} onChange={onTarget} />
      <div
        role="button"
        tabIndex={0}
        aria-label={target ? `Largar, colar ou escolher ficheiros para enviar a ${target.name}` : "Largar, colar ou escolher ficheiros para partilhar"}
        onClick={() => choose("files")}
        onKeyDown={(event) => event.target === event.currentTarget && (event.key === "Enter" || event.key === " ") && choose("files")}
        onDragOver={(event) => {
          event.preventDefault();
          setOver(true);
        }}
        onDragLeave={() => setOver(false)}
        onDrop={async (event) => {
          event.preventDefault();
          event.stopPropagation();
          setOver(false);
          onDrafts(await draftsFromDataTransfer(event.dataTransfer));
        }}
        className={cn(
          "group relative flex cursor-pointer flex-col items-center gap-4 rounded-lg border border-dashed bg-card px-4 py-8 text-center transition-colors sm:px-6 sm:py-10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40",
          over ? "border-primary bg-primary/10" : "border-input hover:border-foreground/40",
        )}
      >
        <div className={cn("rounded-lg bg-muted p-3 text-muted-foreground transition-colors", (over || target) && "bg-primary/10 text-primary")}>
          <UploadCloud className="h-6 w-6" />
        </div>
        <div className="space-y-1.5">
          <p className="text-base font-semibold tracking-tight [overflow-wrap:anywhere]">{pending ? "A preparar…" : target ? `Enviar para ${target.name}` : "Largue ficheiros ou pastas aqui"}</p>
          <p className="mx-auto max-w-md text-sm text-muted-foreground">
            {target
              ? `Largue, cole com Ctrl+V ou clique para escolher. Até 128 MB por ficheiro; ${target.mobile ? "aparecem no app desse celular." : "o outro computador aceita-os em Receber."}`
              : "Cole com Ctrl+V ou clique para escolher. Nada é carregado para o servidor: o Bindnet lê do disco quando alguém abre o link. As partilhas sobrevivem a recarregar a página; com o painel fechado ficam em espera."}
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
          onDrafts(draftsFromFileList(event.target.files, false));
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
          onDrafts(draftsFromFileList(event.target.files, true));
          event.target.value = "";
        }}
      />
      <DirectSendList jobs={direct.jobs} onRetry={direct.retry} onClear={direct.clear} />
      <Tabs defaultValue="active">
        <TabsList>
          <TabsTrigger value="active">
            Partilhas ativas
            {active > 0 && <Badge variant="secondary">{active}</Badge>}
          </TabsTrigger>
          <TabsTrigger value="history">Histórico</TabsTrigger>
        </TabsList>
        <TabsContent value="active">
          <RelayShareList />
        </TabsContent>
        <TabsContent value="history">
          <FileHistoryList direction="sent" />
        </TabsContent>
      </Tabs>
      <FolderPickerDialog open={folderDialog} onOpenChange={setFolderDialog} onChoose={() => choose("folder")} onDrafts={onDrafts} />
    </div>
  );
}
