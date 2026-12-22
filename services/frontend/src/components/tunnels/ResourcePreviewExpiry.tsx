import { useState } from "react";
import { Timer } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { useTunnelApi } from "./useTunnelAccount";
import { useTunnelMutation } from "./useTunnels";
import type { TunnelResource } from "./types";

const OPTIONS = [
  { hours: 1, label: "1 hora" },
  { hours: 24, label: "1 dia" },
  { hours: 72, label: "3 dias" },
  { hours: 168, label: "1 semana" },
];

export function PreviewExpiryBadge({ resource }: { resource: TunnelResource }) {
  if (!resource.expiresAt) return null;
  return (
    <Badge variant="outline" className="gap-1 border-amber-500/50 text-amber-600 dark:text-amber-400">
      <Timer className="h-3 w-3" />
      Pré-visualização até {new Date(resource.expiresAt).toLocaleString("pt-PT", { dateStyle: "short", timeStyle: "short" })}
    </Badge>
  );
}

// Transforma um recurso gerido num link de pré-visualização: ao expirar, o
// Bindnet remove-o do Pangolin (a aplicação local continua a correr).
export function ResourcePreviewExpiry({ resource, disabled }: { resource: TunnelResource; disabled: boolean }) {
  const api = useTunnelApi();
  const [open, setOpen] = useState(false);
  const setExpiry = useTunnelMutation(
    (hours: number) => api.put(`/tunnels/resources/${resource.resourceId}/expiry`, { hours }),
    "Validade atualizada.",
  );
  const choose = (hours: number) => setExpiry.mutate(hours, { onSuccess: () => setOpen(false) });

  return (
    <>
      <Button size="sm" variant="outline" disabled={disabled} aria-label={`Validade de ${resource.name}`} onClick={() => setOpen(true)}>
        <Timer className="h-4 w-4 sm:mr-2" />
        <span className="hidden sm:inline">Validade</span>
      </Button>
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>Link de pré-visualização</DialogTitle>
            <DialogDescription>
              Partilhe {resource.fullDomain || resource.name} por tempo limitado. Quando a validade acaba, o recurso é
              removido do Pangolin automaticamente (verificação a cada minuto). A aplicação local não é afetada.
            </DialogDescription>
          </DialogHeader>
          <div className="grid grid-cols-2 gap-2">
            {OPTIONS.map((option) => (
              <Button key={option.hours} variant="outline" disabled={setExpiry.isPending} onClick={() => choose(option.hours)}>
                Expira em {option.label}
              </Button>
            ))}
          </div>
          <DialogFooter>
            {resource.expiresAt && (
              <Button variant="ghost" disabled={setExpiry.isPending} onClick={() => choose(0)}>
                Tornar permanente
              </Button>
            )}
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
