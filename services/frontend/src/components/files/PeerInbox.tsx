import { Check, Inbox, Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { ReceivedFile } from "@/components/files/usePeerFiles";
import { usePeerFiles } from "@/components/files/usePeerFiles";
import { formatBytes } from "@/lib/format-bytes";

// O que computadores e celulares da malha enviaram e espera aceitação.
export function PeerInbox({ files }: { files: ReceivedFile[] }) {
  const { accept, discard } = usePeerFiles("");
  if (files.length === 0) return null;
  const busy = accept.isPending || discard.isPending;
  return (
    <section className="space-y-3 rounded-lg border border-primary/40 bg-primary/5 p-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h3 className="flex items-center gap-2 text-sm font-semibold">
          <Inbox className="h-4 w-4 text-primary" />
          {files.length === 1 ? "1 ficheiro à espera de aceitação" : `${files.length} ficheiros à espera de aceitação`}
        </h3>
        {files.length > 1 && (
          <Button size="sm" disabled={busy} onClick={() => files.forEach((file) => accept.mutate(file.id))}>
            <Check className="h-4 w-4" />
            Aceitar todos
          </Button>
        )}
      </div>
      {files.map((file) => (
        <div key={file.id} className="flex flex-col gap-2 rounded-lg border bg-card p-3 sm:flex-row sm:items-center sm:justify-between">
          <div className="min-w-0">
            <p className="text-sm font-medium [overflow-wrap:anywhere]">{file.name}</p>
            <p className="text-xs text-muted-foreground">
              de {file.peerName} · {formatBytes(file.sizeBytes)} · {new Date(file.createdAt).toLocaleString("pt-PT", { dateStyle: "short", timeStyle: "short" })}
            </p>
          </div>
          <div className="flex shrink-0 justify-end gap-1">
            <Button size="sm" variant="outline" disabled={busy} onClick={() => accept.mutate(file.id)}>
              <Check className="h-4 w-4" />
              Aceitar
            </Button>
            <Button size="sm" variant="ghost" aria-label={`Descartar ${file.name}`} disabled={busy} onClick={() => discard.mutate(file.id)}>
              <Trash2 className="h-4 w-4" />
            </Button>
          </div>
        </div>
      ))}
    </section>
  );
}
