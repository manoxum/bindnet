import { useState } from "react";
import { Download, FolderOpen, QrCode, RefreshCw, Trash2 } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { formatBytes } from "@/lib/format-bytes";
import { FileQrDialog } from "@/components/files/FileQrDialog";
import { FileShareOptions } from "@/components/files/FileShareOptions";
import { FileUploadButton } from "@/components/files/FileUploadButton";
import { useSharedFiles, type SharedFile } from "@/components/files/useSharedFiles";
import { portalUrl } from "@/lib/upload-file";

export function SharedFilesCard() {
  const { files, invalidate, remove, rotate } = useSharedFiles();
  const [qrFile, setQrFile] = useState<SharedFile | null>(null);
  const [publicQr, setPublicQr] = useState<{ name: string; url: string } | null>(null);

  return (
    <Card>
      <CardHeader className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
        <div className="space-y-1.5">
          <CardTitle className="flex items-center gap-2">
            <FolderOpen className="h-5 w-5 text-primary" />
            Ficheiros partilhados
          </CardTitle>
          <CardDescription>
            Guardados no disco deste servidor (até 128 MB cada). Cada ficheiro tem um link próprio que qualquer
            dispositivo da rede abre sem login: partilhe-o só com quem deve ter o ficheiro.
          </CardDescription>
        </div>
        <FileUploadButton url="/api/files" onUploaded={invalidate} />
      </CardHeader>
      <CardContent className="space-y-2">
        {(files.data ?? []).map((file) => (
          <div key={file.id} className="flex flex-col gap-2 rounded-md border p-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="min-w-0">
              <p className="flex flex-wrap items-center gap-2 break-all font-medium">
                {file.name}
                {file.boxId && <Badge variant="outline">Recebido</Badge>}
              </p>
              <p className="text-xs text-muted-foreground">
                {formatBytes(file.sizeBytes)} · {new Date(file.createdAt).toLocaleString("pt-PT")} · {file.downloads} download(s)
              </p>
              <FileShareOptions file={file} onPublicLink={(url) => setPublicQr({ name: file.name, url })} />
            </div>
            <div className="flex flex-wrap gap-1 self-start">
              <a
                href={`/api/files/item/${file.id}/download`}
                aria-label="Descarregar"
                className="inline-flex h-9 items-center justify-center rounded-md border px-3 hover:bg-accent"
              >
                <Download className="h-4 w-4" />
              </a>
              <Button size="sm" variant="outline" aria-label="Link e QR" onClick={() => setQrFile(file)}>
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
        ))}
        {files.data?.length === 0 && <p className="text-sm text-muted-foreground">Nenhum ficheiro ainda.</p>}
      </CardContent>
      <FileQrDialog
        title={qrFile?.name ?? ""}
        description="Aponte a câmara de um dispositivo na mesma rede para descarregar."
        url={qrFile ? portalUrl(`/api/files/s/${qrFile.shareToken}`) : null}
        onClose={() => setQrFile(null)}
      />
      <FileQrDialog
        title={publicQr?.name ?? ""}
        description="Link público pelo gateway da malha (Pangolin): abre-se de qualquer rede."
        url={publicQr?.url ?? null}
        onClose={() => setPublicQr(null)}
      />
    </Card>
  );
}
