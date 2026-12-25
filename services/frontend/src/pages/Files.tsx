import { useCallback, useEffect, useState } from "react";
import { Inbox, Send, UploadCloud } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { ReceivePanel } from "@/components/files/ReceivePanel";
import { SendPanel } from "@/components/files/SendPanel";
import { useDirectSend } from "@/components/files/useDirectSend";
import { usePeerFiles } from "@/components/files/usePeerFiles";
import { useRelayShares, useShareStarter } from "@/components/files/useRelayShares";
import { useSharedFiles } from "@/components/files/useSharedFiles";
import { usePageHeader } from "@/hooks/usePageHeader";
import { draftsFromClipboard, draftsFromDataTransfer, type ShareDraft } from "@/lib/pick-files";

const TABS = ["send", "receive"] as const;
type Tab = (typeof TABS)[number];
// #mesh: avisos antigos apontavam para o separador da malha, agora em Receber.
const initialTab = (): Tab => (window.location.hash === "#mesh" ? "receive" : (TABS.find((tab) => tab === window.location.hash.slice(1)) ?? "send"));

export function FilesPage() {
  usePageHeader({
    title: "Ficheiros",
    description: "Envie e receba ficheiros e pastas por link ou QR, ou diretamente com os computadores e celulares da malha.",
  });
  const [tab, setTab] = useState<Tab>(initialTab);
  const [dragging, setDragging] = useState(false);
  const { start, pending: preparing } = useShareStarter();
  const direct = useDirectSend();
  const { peers, inbox } = usePeerFiles("");
  const devices = peers.data ?? [];
  const [targetId, setTargetId] = useState<string | null>(null);
  const target = devices.find((peer) => peer.id === targetId) ?? null;
  const pending = (inbox.data ?? []).filter((file) => file.state === "pending");
  const { shares } = useRelayShares();
  const { boxes } = useSharedFiles();

  const changeTab = (next: string) => {
    setTab(next as Tab);
    window.history.replaceState(null, "", `#${next}`);
  };

  // Sem destino escolhido cria um link; com destino envia já para lá.
  const { send } = direct;
  const deliver = useCallback((drafts: ShareDraft[]) => (target ? send(target, drafts) : start(drafts)), [target, send, start]);

  // Colar (Ctrl+V) e largar em qualquer ponto da página partilham o que vier.
  useEffect(() => {
    let depth = 0;
    const hasFiles = (event: DragEvent) => Array.from(event.dataTransfer?.types ?? []).includes("Files");
    const onEnter = (event: DragEvent) => {
      if (!hasFiles(event)) return;
      depth += 1;
      setDragging(true);
    };
    const onLeave = () => {
      depth = Math.max(0, depth - 1);
      if (depth === 0) setDragging(false);
    };
    const onOver = (event: DragEvent) => hasFiles(event) && event.preventDefault();
    const onDrop = async (event: DragEvent) => {
      if (!hasFiles(event) || !event.dataTransfer) return;
      event.preventDefault();
      depth = 0;
      setDragging(false);
      changeTab("send");
      deliver(await draftsFromDataTransfer(event.dataTransfer));
    };
    const onPaste = (event: ClipboardEvent) => {
      const target = event.target as HTMLElement | null;
      if (target && (target.tagName === "INPUT" || target.tagName === "TEXTAREA" || target.isContentEditable)) return;
      const drafts = draftsFromClipboard(event);
      if (drafts.length > 0) {
        event.preventDefault();
        changeTab("send");
        deliver(drafts);
      }
    };
    window.addEventListener("dragenter", onEnter);
    window.addEventListener("dragleave", onLeave);
    window.addEventListener("dragover", onOver);
    window.addEventListener("drop", onDrop);
    document.addEventListener("paste", onPaste);
    return () => {
      window.removeEventListener("dragenter", onEnter);
      window.removeEventListener("dragleave", onLeave);
      window.removeEventListener("dragover", onOver);
      window.removeEventListener("drop", onDrop);
      document.removeEventListener("paste", onPaste);
    };
  }, [deliver]);

  return (
    <div className="w-full space-y-6">
      <Tabs value={tab} onValueChange={changeTab} className="space-y-5">
        <TabsList className="[&_svg]:hidden sm:[&_svg]:block">
          <TabsTrigger value="send">
            <Send className="h-4 w-4" />
            Enviar
            {(shares.data?.length ?? 0) > 0 && <Badge variant="secondary">{shares.data?.length}</Badge>}
          </TabsTrigger>
          <TabsTrigger value="receive">
            <Inbox className="h-4 w-4" />
            Receber
            {pending.length > 0 ? <Badge>{pending.length}</Badge> : (boxes.data?.length ?? 0) > 0 && <Badge variant="secondary">{boxes.data?.length}</Badge>}
          </TabsTrigger>
        </TabsList>
        <TabsContent value="send">
          <SendPanel peers={devices} target={target} onTarget={(peer) => setTargetId(peer?.id ?? null)} onDrafts={deliver} pending={preparing} direct={direct} />
        </TabsContent>
        <TabsContent value="receive">
          <ReceivePanel peers={devices} pending={pending} />
        </TabsContent>
      </Tabs>
      {dragging && (
        <div className="pointer-events-none fixed inset-0 z-50 grid place-items-center bg-background/80 backdrop-blur-sm">
          <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed border-primary bg-card px-8 py-10 text-center shadow-elevated sm:px-16">
            <UploadCloud className="h-8 w-8 text-primary" />
            <p className="text-lg font-semibold">{target ? `Largue para enviar a ${target.name}` : "Largue para partilhar"}</p>
            <p className="text-sm text-muted-foreground">{target ? "Vai diretamente para esse dispositivo." : "Ficheiros e pastas, sem carregar nada para o servidor."}</p>
          </div>
        </div>
      )}
    </div>
  );
}
