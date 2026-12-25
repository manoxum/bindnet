import { useState } from "react";
import { FolderUp, ShieldCheck } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { canPickByHandle, draftsFromDataTransfer, type ShareDraft } from "@/lib/pick-files";
import { cn } from "@/lib/utils";

interface Props {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  /** Abre o seletor de pastas do browser (a permissão pedida por ele é nativa). */
  onChoose: () => void;
  onDrafts: (drafts: ShareDraft[]) => void;
}

// Passo temático antes do seletor nativo: explica o que vai acontecer e deixa
// largar a pasta aqui, o que dispensa por completo o pedido do browser.
export function FolderPickerDialog({ open, onOpenChange, onChoose, onDrafts }: Props) {
  const [over, setOver] = useState(false);
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Partilhar uma pasta</DialogTitle>
          <DialogDescription>Os ficheiros não são enviados para o Bindnet: são lidos do disco só quando alguém os pede.</DialogDescription>
        </DialogHeader>
        <div
          onDragOver={(event) => {
            event.preventDefault();
            setOver(true);
          }}
          onDragLeave={() => setOver(false)}
          onDrop={async (event) => {
            event.preventDefault();
            setOver(false);
            onDrafts(await draftsFromDataTransfer(event.dataTransfer));
            onOpenChange(false);
          }}
          className={cn(
            "flex flex-col items-center gap-2 rounded-lg border border-dashed px-4 py-8 text-center transition-colors",
            over ? "border-primary bg-primary/10" : "border-border bg-muted/30",
          )}
        >
          <FolderUp className="h-6 w-6 text-muted-foreground" />
          <p className="text-sm font-medium">Largue a pasta aqui</p>
          <p className="text-xs text-muted-foreground">Sem pedido de permissão do browser.</p>
        </div>
        <div className="flex items-start gap-2 rounded-lg bg-muted/50 p-3 text-xs text-muted-foreground">
          <ShieldCheck className="mt-0.5 h-4 w-4 shrink-0 text-primary" />
          <p>
            {canPickByHandle()
              ? "Ao escolher a pasta, o browser pede permissão só de leitura. Esse aviso é do próprio browser e não pode ser personalizado."
              : "Este browser mostra «Upload de N ficheiros» ao escolher uma pasta. Nada é enviado, é só o nome que o browser dá à permissão de leitura; largar a pasta acima evita o aviso."}
          </p>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Cancelar
          </Button>
          <Button
            onClick={() => {
              onOpenChange(false);
              onChoose();
            }}
          >
            <FolderUp className="h-4 w-4" />
            Escolher pasta…
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
