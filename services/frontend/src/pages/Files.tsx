import { useEffect, useState } from "react";
import { Inbox, Network, Send, UploadCloud } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { PeerFilesCard } from "@/components/files/PeerFilesCard";
import { ReceivePanel } from "@/components/files/ReceivePanel";
import { SendPanel } from "@/components/files/SendPanel";
import { useRelayShares, useShareStarter } from "@/components/files/useRelayShares";
import { useSharedFiles } from "@/components/files/useSharedFiles";
import { usePageHeader } from "@/hooks/usePageHeader";
import { draftsFromClipboard, draftsFromDataTransfer } from "@/lib/pick-files";

const TABS = ["send", "receive", "mesh"] as const;
type Tab = (typeof TABS)[number];
const initialTab = (): Tab => (TABS.find((tab) => tab === window.location.hash.slice(1)) ?? "send");

export function FilesPage() {
  usePageHeader({
    title: "Ficheiros",
    description: "Envie e receba ficheiros e pastas na rede local por link ou QR, sem instalar nada nos outros dispositivos.",
  });
  const [tab, setTab] = useState<Tab>(initialTab);
  const [dragging, setDragging] = useState(false);
  const { start } = useShareStarter();
  const { shares } = useRelayShares();
  const { boxes } = useSharedFiles();

  const changeTab = (next: string) => {
    setTab(next as Tab);
    window.history.replaceState(null, "", `#${next}`);
  };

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
      start(await draftsFromDataTransfer(event.dataTransfer));
    };
    const onPaste = (event: ClipboardEvent) => {
      const target = event.target as HTMLElement | null;
      if (target && (target.tagName === "INPUT" || target.tagName === "TEXTAREA" || target.isContentEditable)) return;
      const drafts = draftsFromClipboard(event);
      if (drafts.length > 0) {
        event.preventDefault();
        changeTab("send");
        start(drafts);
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
  }, [start]);

  return (
    <div className="w-full space-y-6">
      <Tabs value={tab} onValueChange={changeTab} className="space-y-6">
        <TabsList className="grid h-auto w-full grid-cols-3 gap-1 p-1.5 sm:w-fit sm:min-w-[26rem]">
          <TabsTrigger value="send" className="gap-2 py-2.5">
            <Send className="h-4 w-4" />
            Enviar
            {(shares.data?.length ?? 0) > 0 && <Badge variant="secondary">{shares.data?.length}</Badge>}
          </TabsTrigger>
          <TabsTrigger value="receive" className="gap-2 py-2.5">
            <Inbox className="h-4 w-4" />
            Receber
            {(boxes.data?.length ?? 0) > 0 && <Badge variant="secondary">{boxes.data?.length}</Badge>}
          </TabsTrigger>
          <TabsTrigger value="mesh" className="gap-2 py-2.5">
            <Network className="h-4 w-4" />
            Malha
          </TabsTrigger>
        </TabsList>
        <TabsContent value="send">
          <SendPanel />
        </TabsContent>
        <TabsContent value="receive">
          <ReceivePanel />
        </TabsContent>
        <TabsContent value="mesh">
          <PeerFilesCard />
        </TabsContent>
      </Tabs>
      {dragging && (
        <div className="pointer-events-none fixed inset-0 z-50 grid place-items-center bg-background/80 backdrop-blur-sm">
          <div className="flex flex-col items-center gap-3 rounded-3xl border-2 border-dashed border-primary bg-card/90 px-16 py-14 shadow-2xl">
            <UploadCloud className="h-12 w-12 animate-bounce text-primary" />
            <p className="text-lg font-semibold">Largue para partilhar</p>
            <p className="text-sm text-muted-foreground">Ficheiros e pastas, sem carregar nada para o servidor.</p>
          </div>
        </div>
      )}
    </div>
  );
}
