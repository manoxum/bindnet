import { TriangleAlert } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import type { AppConflict } from "@/lib/apps";

interface ReplaceSiteDialogProps {
  appName?: string;
  conflict: AppConflict | null;
  pending: boolean;
  onCancel: () => void;
  onConfirm: () => void;
}

// Pede confirmação para substituir os sites do nginx que já servem o
// domínio da aplicação (ex.: uma integração feita à mão antes do Bindnet).
export function ReplaceSiteDialog({ appName, conflict, pending, onCancel, onConfirm }: ReplaceSiteDialogProps) {
  const sites = conflict?.sites ?? [];
  return (
    <Dialog open={!!conflict} onOpenChange={(open) => !open && onCancel()}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <div className="flex items-center gap-3">
            <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-primary/10 text-primary">
              <TriangleAlert className="h-5 w-5" />
            </div>
            <DialogTitle>Substituir {sites.length > 1 ? "os sites existentes" : "o site existente"}?</DialogTitle>
          </div>
          <DialogDescription className="pt-1">
            {conflict?.domain} já é servido no nginx. Para integrar {appName ?? "a aplicação"}, o Bindnet desativa{" "}
            {sites.length > 1 ? "estes sites" : "este site"} e cria o seu. O ficheiro fica guardado e volta a ser
            ativado se remover a integração.
          </DialogDescription>
        </DialogHeader>
        <ul className="space-y-2">
          {sites.map((site) => (
            <li key={site.name} className="rounded-lg border p-3">
              <p className="break-all font-mono text-sm font-medium">{site.name}</p>
              <p className="mt-1 break-all font-mono text-xs text-muted-foreground">{site.serverNames.join(" ")}</p>
            </li>
          ))}
        </ul>
        {sites.some((site) => site.serverNames.length > 1) && (
          <p className="text-xs text-muted-foreground">
            Enquanto estiver desativado, os outros nomes deste site deixam de responder.
          </p>
        )}
        <DialogFooter>
          <Button variant="outline" onClick={onCancel} disabled={pending}>
            Cancelar
          </Button>
          <Button onClick={onConfirm} disabled={pending}>
            {pending ? "A integrar..." : "Substituir e integrar"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
