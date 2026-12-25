import { Download, Loader2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { usePeerFiles, type FilePeer } from "@/components/files/usePeerFiles";
import { formatBytes } from "@/lib/format-bytes";

const note = "rounded-lg border border-dashed px-4 py-10 text-center text-sm text-muted-foreground";

// Receber de um dispositivo escolhido: o que um computador partilha com os
// pares; um celular não tem lista, é ele que envia.
export function PeerShared({ peer }: { peer: FilePeer }) {
  const { shared, fetchFile } = usePeerFiles(peer.mobile ? "" : peer.id);
  if (peer.mobile) {
    return (
      <p className={note}>
        {peer.via
          ? `No app desse celular, abra Ficheiros e escolha este computador, se ${peer.via} lhe tiver libertado a malha.`
          : `No app de ${peer.name}, abra Ficheiros e escolha o que enviar. Aparece aqui, à espera de aceitação.`}
      </p>
    );
  }
  if (shared.isPending) {
    return (
      <p className={`${note} flex items-center justify-center gap-2`}>
        <Loader2 className="h-4 w-4 animate-spin" /> A perguntar a {peer.name}…
      </p>
    );
  }
  if (shared.isError) return <p className={note}>Não foi possível falar com {peer.name}. Confirme que está ligado.</p>;
  if (shared.data.length === 0) return <p className={note}>{peer.name} não partilha ficheiros. Nesse computador, ligue «Visível para pares» no ficheiro.</p>;
  return (
    <div className="space-y-2">
      {shared.data.map((file) => (
        <div key={file.id} className="flex items-center justify-between gap-3 rounded-lg border bg-card p-3">
          <div className="min-w-0">
            <p className="text-sm font-medium [overflow-wrap:anywhere]">{file.name}</p>
            <p className="text-xs text-muted-foreground">{formatBytes(file.sizeBytes)}</p>
          </div>
          <Button size="sm" variant="outline" className="shrink-0" disabled={fetchFile.isPending} onClick={() => fetchFile.mutate({ peer: peer.id, id: file.id })}>
            <Download className="h-4 w-4" />
            Guardar aqui
          </Button>
        </div>
      ))}
    </div>
  );
}
