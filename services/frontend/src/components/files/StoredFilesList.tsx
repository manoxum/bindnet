import { useState } from "react";
import { Download, QrCode, RefreshCw, Trash2 } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { FileQrDialog } from "@/components/files/FileQrDialog";
import { FileShareOptions } from "@/components/files/FileShareOptions";
import { useSharedFiles, type SharedFile } from "@/components/files/useSharedFiles";
import { formatBytes } from "@/lib/format-bytes";
import { portalUrl } from "@/lib/upload-file";

// Ficheiros guardados no disco do servidor: os que chegaram por caixas de
// receção, os aceites de pares e os enviados antes do relay existir.
export function StoredFilesList() {
  const { files, remove, rotate } = useSharedFiles();
  const [qrFile, setQrFile] = useState<SharedFile | null>(null);
  const [publicQr, setPublicQr] = useState<{ name: string; url: string } | null>(null);
  const list = files.data ?? [];
  if (list.length === 0) return <p className="rounded-lg border border-dashed px-4 py-10 text-center text-sm text-muted-foreground">Nenhum ficheiro guardado no servidor.</p>;
  return (
    <div className="space-y-2">
      {list.map((file) => (
        <div key={file.id} className="rounded-lg border bg-card p-3">
          <div className="flex flex-col justify-between gap-2 sm:flex-row sm:items-start">
            <div className="min-w-0">
              <p className="flex flex-wrap items-center gap-2 text-sm [overflow-wrap:anywhere] font-medium">
                {file.name}
                <Badge variant="outline">{file.boxId ? "Caixa" : "Servidor"}</Badge>
              </p>
              <p className="text-xs text-muted-foreground">
                {formatBytes(file.sizeBytes)} · {new Date(file.createdAt).toLocaleString("pt-PT")} · {file.downloads} download(s)
              </p>
            </div>
            <div className="flex shrink-0 justify-end gap-1">
              <a href={`/api/files/item/${file.id}/download`} aria-label="Descarregar" className="inline-flex h-9 items-center justify-center rounded-md px-3 hover:bg-muted">
                <Download className="h-4 w-4" />
              </a>
              <Button size="sm" variant="ghost" aria-label="Link e QR" onClick={() => setQrFile(file)}>
                <QrCode className="h-4 w-4" />
              </Button>
              <Button size="sm" variant="ghost" aria-label="Gerar link novo" onClick={() => rotate.mutate(file.id)}>
                <RefreshCw className="h-4 w-4" />
              </Button>
              <Button size="sm" variant="ghost" aria-label="Apagar" onClick={() => remove.mutate(file.id)}>
                <Trash2 className="h-4 w-4" />
              </Button>
            </div>
          </div>
          <FileShareOptions file={file} onPublicLink={(url) => setPublicQr({ name: file.name, url })} />
        </div>
      ))}
      <FileQrDialog
        title={qrFile?.name ?? ""}
        description="Aponte a câmara de um dispositivo na mesma rede para descarregar."
        url={qrFile ? portalUrl(`/api/files/s/${qrFile.shareToken}`) : null}
        onClose={() => setQrFile(null)}
      />
      <FileQrDialog title={publicQr?.name ?? ""} description="Link público pelo gateway da malha (Pangolin): abre-se de qualquer rede." url={publicQr?.url ?? null} onClose={() => setPublicQr(null)} />
    </div>
  );
}
