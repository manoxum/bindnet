import { useState } from "react";
import { Folder, Globe, Inbox, QrCode, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { Label } from "@/components/ui/label";
import { FileQrDialog } from "@/components/files/FileQrDialog";
import { HostFolderPicker } from "@/components/files/HostFolderPicker";
import { useSharedFiles, type DropBox } from "@/components/files/useSharedFiles";
import { portalUrl } from "@/lib/upload-file";

const boxUrl = (box: DropBox) => portalUrl(`/api/files/box/${box.id}`);

// Caixa de receção: um link/QR temporário por onde um telemóvel envia
// ficheiros para este servidor sem login nem app.
export function DropBoxesCard() {
  const { boxes, createBox, closeBox, setBoxPublic } = useSharedFiles();
  const [name, setName] = useState("");
  const [hours, setHours] = useState(1);
  const [publicLink, setPublicLink] = useState(false);
  const [hostFolder, setHostFolder] = useState("");
  const [qrBox, setQrBox] = useState<DropBox | null>(null);

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <Inbox className="h-5 w-5 text-primary" />
          Receber de um telemóvel
        </CardTitle>
        <CardDescription>
          Crie uma caixa de receção temporária e leia o QR no telemóvel: os ficheiros enviados aparecem na lista acima,
          marcados como «Recebido».
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
          <div className="flex-1 space-y-2">
            <Label htmlFor="box-name">Nome</Label>
            <Input id="box-name" value={name} maxLength={80} placeholder="ex.: Fotos do telemóvel" onChange={(e) => setName(e.target.value)} />
          </div>
          <div className="space-y-2">
            <Label htmlFor="box-hours">Válida por (horas)</Label>
            <Input id="box-hours" type="number" min={1} max={168} className="sm:w-32" value={hours} onChange={(e) => setHours(Math.min(168, Math.max(1, Number(e.target.value) || 1)))} />
          </div>
          <Button
            disabled={createBox.isPending}
            onClick={() => createBox.mutate({ name, hours, publicLink, hostFolder }, { onSuccess: (box) => { setName(""); setQrBox(box); } })}
          >
            Criar caixa
          </Button>
        </div>
        <HostFolderPicker value={hostFolder} onChange={setHostFolder} />
        <label className="flex items-center gap-2 text-sm">
          <Switch aria-label="Link público" checked={publicLink} onCheckedChange={setPublicLink} />
          <Globe className="h-4 w-4" /> Disponibilizar também pelo link público (gateway da malha / Pangolin)
        </label>
        {(boxes.data ?? []).map((box) => (
          <div key={box.id} className="flex items-center justify-between gap-2 rounded-md border p-3">
            <div className="min-w-0">
              <p className="truncate font-medium">{box.name}</p>
              <p className="text-xs text-muted-foreground">
                {box.files} ficheiro(s) · expira {new Date(box.expiresAt).toLocaleString("pt-PT")}
              </p>
              {box.hostFolder && (
                <p className="flex items-center gap-1 truncate text-xs text-muted-foreground">
                  <Folder className="h-3 w-3 shrink-0" /> {box.hostFolder === "." ? "Pasta do host (raiz)" : box.hostFolder}
                </p>
              )}
            </div>
            <div className="flex items-center gap-1">
              <label className="mr-1 flex items-center gap-1 text-xs text-muted-foreground">
                <Switch aria-label="Link público" checked={!!box.publicLink} onCheckedChange={(enabled) => setBoxPublic.mutate({ id: box.id, enabled })} />
                <Globe className="h-3.5 w-3.5" />
              </label>
              <Button size="sm" variant="outline" aria-label="Mostrar QR" onClick={() => setQrBox(box)}>
                <QrCode className="h-4 w-4" />
              </Button>
              <Button size="sm" variant="ghost" aria-label="Fechar caixa" onClick={() => closeBox.mutate(box.id)}>
                <X className="h-4 w-4" />
              </Button>
            </div>
          </div>
        ))}
      </CardContent>
      <FileQrDialog
        title={qrBox?.name ?? ""}
        description="Leia no telemóvel (na mesma rede) e escolha os ficheiros a enviar."
        url={qrBox ? (qrBox.publicUrl ?? boxUrl(qrBox)) : null}
        onClose={() => setQrBox(null)}
      />
    </Card>
  );
}
