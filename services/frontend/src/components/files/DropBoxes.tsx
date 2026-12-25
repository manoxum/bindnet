import { useState } from "react";
import { ChevronDown, Folder, Globe, Plus, QrCode, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { FileQrDialog } from "@/components/files/FileQrDialog";
import { HostFolderPicker } from "@/components/files/HostFolderPicker";
import { useSharedFiles, type DropBox } from "@/components/files/useSharedFiles";
import { portalUrl } from "@/lib/upload-file";
import { cn } from "@/lib/utils";

const boxUrl = (box: DropBox) => portalUrl(`/api/files/box/${box.id}`);

// Caixas de receção temporárias: link/QR para qualquer dispositivo enviar sem login.
export function DropBoxes() {
  const { boxes, createBox, closeBox, setBoxPublic } = useSharedFiles();
  const [name, setName] = useState("");
  const [hours, setHours] = useState(1);
  const [publicLink, setPublicLink] = useState(false);
  const [hostFolder, setHostFolder] = useState("");
  const [advanced, setAdvanced] = useState(false);
  const [qrBox, setQrBox] = useState<DropBox | null>(null);
  const open = boxes.data ?? [];

  return (
    <div className="space-y-4">
      <p className="max-w-3xl text-sm text-muted-foreground">
        Abra uma caixa temporária e leia o QR no telemóvel (ou noutro computador): os ficheiros enviados ficam guardados neste servidor, sem instalar nada.
      </p>
      <div className="space-y-3 rounded-lg border bg-card p-4">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
          <div className="flex-1 space-y-1.5">
            <Label htmlFor="box-name">Nome da caixa</Label>
            <Input id="box-name" value={name} maxLength={80} placeholder="ex.: Fotos do telemóvel" onChange={(e) => setName(e.target.value)} />
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="box-hours">Horas</Label>
            <Input id="box-hours" type="number" min={1} max={168} className="sm:w-20" value={hours} onChange={(e) => setHours(Math.min(168, Math.max(1, Number(e.target.value) || 1)))} />
          </div>
          <Button
            disabled={createBox.isPending}
            onClick={() => createBox.mutate({ name, hours, publicLink, hostFolder }, { onSuccess: (box) => { setName(""); setQrBox(box); } })}
          >
            <Plus className="h-4 w-4" />
            Abrir caixa
          </Button>
        </div>
        <button type="button" className="-my-1 flex min-h-10 items-center gap-1 text-sm text-muted-foreground hover:text-foreground" onClick={() => setAdvanced((v) => !v)}>
          <ChevronDown className={cn("h-3.5 w-3.5 transition-transform", advanced && "rotate-180")} />
          Destino e link público
        </button>
        {advanced && (
          <div className="space-y-3">
            <HostFolderPicker value={hostFolder} onChange={setHostFolder} />
            <label className="flex items-center gap-2 text-sm">
              <Switch aria-label="Link público" checked={publicLink} onCheckedChange={setPublicLink} />
              <Globe className="h-4 w-4" /> Disponibilizar também pelo link público (gateway da malha / Pangolin)
            </label>
          </div>
        )}
      </div>

      {open.length > 0 && (
        <div className="space-y-2">
          {open.map((box) => (
            <div key={box.id} className="flex flex-wrap items-center justify-between gap-x-2 gap-y-1 rounded-lg border bg-card p-3">
              <div className="min-w-0 flex-1 basis-48">
                <p className="truncate text-sm font-medium">{box.name}</p>
                <p className="text-xs text-muted-foreground">
                  {box.files} ficheiro(s) · expira {new Date(box.expiresAt).toLocaleString("pt-PT", { dateStyle: "short", timeStyle: "short" })}
                </p>
                {box.hostFolder && (
                  <p className="flex items-center gap-1 truncate text-xs text-muted-foreground">
                    <Folder className="h-3 w-3 shrink-0" /> {box.hostFolder === "." ? "Pasta do host (raiz)" : box.hostFolder}
                  </p>
                )}
              </div>
              <div className="ml-auto flex shrink-0 items-center gap-1">
                <label className="mr-1 flex items-center gap-1 text-xs text-muted-foreground" title="Link público (gateway)">
                  <Switch aria-label="Link público" checked={!!box.publicLink} onCheckedChange={(enabled) => setBoxPublic.mutate({ id: box.id, enabled })} />
                  <Globe className="h-3.5 w-3.5" />
                </label>
                <Button size="sm" variant="ghost" aria-label="Mostrar QR" onClick={() => setQrBox(box)}>
                  <QrCode className="h-4 w-4" />
                </Button>
                <Button size="sm" variant="ghost" aria-label="Fechar caixa" onClick={() => closeBox.mutate(box.id)}>
                  <X className="h-4 w-4" />
                </Button>
              </div>
            </div>
          ))}
        </div>
      )}
      <FileQrDialog
        title={qrBox?.name ?? ""}
        description="Leia no telemóvel (na mesma rede) e escolha os ficheiros a enviar."
        url={qrBox ? (qrBox.publicUrl ?? boxUrl(qrBox)) : null}
        onClose={() => setQrBox(null)}
      />
    </div>
  );
}
