import { useState } from "react";
import { QrCode } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { DevicePicker } from "@/components/files/DevicePicker";
import { DropBoxes } from "@/components/files/DropBoxes";
import { FileHistoryList } from "@/components/files/FileHistoryList";
import { PeerInbox } from "@/components/files/PeerInbox";
import { PeerShared } from "@/components/files/PeerShared";
import { StoredFilesList } from "@/components/files/StoredFilesList";
import type { FilePeer, ReceivedFile } from "@/components/files/usePeerFiles";
import { useSharedFiles } from "@/components/files/useSharedFiles";

// Receber: primeiro o que já chegou da malha e espera aceitação; depois a
// origem, que é uma caixa com QR ou um computador ou celular da malha.
export function ReceivePanel({ peers, pending }: { peers: FilePeer[]; pending: ReceivedFile[] }) {
  const { files } = useSharedFiles();
  const [chosen, setChosen] = useState<string | null>(null);
  const source = peers.find((peer) => peer.id === chosen) ?? null;

  return (
    <div className="space-y-6">
      <PeerInbox files={pending} />
      <DevicePicker label="Origem" general={{ icon: QrCode, name: "Caixa com QR", note: "Qualquer pessoa" }} peers={peers} value={source} onChange={(peer) => setChosen(peer?.id ?? null)} />
      {source ? <PeerShared key={source.id} peer={source} /> : <DropBoxes />}
      <Tabs defaultValue="files">
        <TabsList>
          <TabsTrigger value="files">
            Ficheiros
            {(files.data?.length ?? 0) > 0 && <Badge variant="secondary">{files.data?.length}</Badge>}
          </TabsTrigger>
          <TabsTrigger value="history">Histórico</TabsTrigger>
        </TabsList>
        <TabsContent value="files">
          <StoredFilesList />
        </TabsContent>
        <TabsContent value="history">
          <FileHistoryList direction="received" />
        </TabsContent>
      </Tabs>
    </div>
  );
}
