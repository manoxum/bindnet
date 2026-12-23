import { useState } from "react";
import { Check, Download, Network, Trash2 } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { SelectNative } from "@/components/ui/select-native";
import { formatBytes } from "@/lib/format-bytes";
import { usePeerFiles } from "@/components/files/usePeerFiles";

// Ficheiros na malha: o que outros Bindnets enviaram (a aceitar) e o que os
// pares ativos partilham com este.
export function PeerFilesCard() {
  const [peer, setPeer] = useState("");
  const { peers, inbox, shared, accept, discard, fetchFile } = usePeerFiles(peer);
  const pending = (inbox.data ?? []).filter((f) => f.state === "pending");
  const noPeers = peers.data?.length === 0;

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <Network className="h-5 w-5 text-primary" />
          Ficheiros da malha
        </CardTitle>
        <CardDescription>
          Só entre Bindnets emparelhados ativos, até 128 MB por ficheiro. O que um par lhe envia só entra na sua lista
          depois de aceitar.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-5">
        <section className="space-y-2">
          <h3 className="text-sm font-medium">Recebidos de pares {pending.length > 0 && <Badge>{pending.length}</Badge>}</h3>
          {pending.map((file) => (
            <div key={file.id} className="flex flex-col gap-2 rounded-md border p-3 sm:flex-row sm:items-center sm:justify-between">
              <div className="min-w-0">
                <p className="break-all font-medium">{file.name}</p>
                <p className="text-xs text-muted-foreground">
                  de {file.peerName} · {formatBytes(file.sizeBytes)} · {new Date(file.createdAt).toLocaleString("pt-PT")}
                </p>
              </div>
              <div className="flex gap-1">
                <Button size="sm" disabled={accept.isPending} onClick={() => accept.mutate(file.id)}>
                  <Check className="h-4 w-4" />
                  Aceitar
                </Button>
                <Button size="sm" variant="ghost" aria-label="Descartar" onClick={() => discard.mutate(file.id)}>
                  <Trash2 className="h-4 w-4" />
                </Button>
              </div>
            </div>
          ))}
          {pending.length === 0 && <p className="text-sm text-muted-foreground">Nada à espera de aceitação.</p>}
        </section>
        <section className="space-y-2">
          <h3 className="text-sm font-medium">Partilhados pelos pares</h3>
          {noPeers ? (
            <p className="text-sm text-muted-foreground">Sem Bindnets emparelhados ativos (veja Malha → Bindnets).</p>
          ) : (
            <SelectNative value={peer} onChange={(e) => setPeer(e.target.value)} aria-label="Bindnet par">
              <option value="">Escolha um Bindnet…</option>
              {(peers.data ?? []).map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))}
            </SelectNative>
          )}
          {shared.isError && <p className="text-sm text-destructive">Não foi possível falar com esse Bindnet.</p>}
          {(shared.data ?? []).map((file) => (
            <div key={file.id} className="flex items-center justify-between gap-2 rounded-md border p-3">
              <div className="min-w-0">
                <p className="break-all font-medium">{file.name}</p>
                <p className="text-xs text-muted-foreground">{formatBytes(file.sizeBytes)}</p>
              </div>
              <Button size="sm" variant="outline" disabled={fetchFile.isPending} onClick={() => fetchFile.mutate({ peer, id: file.id })}>
                <Download className="h-4 w-4" />
                Guardar aqui
              </Button>
            </div>
          ))}
          {peer !== "" && shared.data?.length === 0 && <p className="text-sm text-muted-foreground">Esse Bindnet não partilha ficheiros.</p>}
        </section>
      </CardContent>
    </Card>
  );
}
