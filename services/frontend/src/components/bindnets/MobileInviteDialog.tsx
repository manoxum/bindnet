import { Copy } from "lucide-react";
import { toast } from "sonner";
import { BrandQr } from "@/components/BrandQr";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { inviteUri, useMobileInvite } from "@/lib/mobileInvite";

interface MobileInviteDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

// QR para o app Android pedir o emparelhamento a este Bindnet (o pedido chega
// depois à caixa de pedidos, onde o dono o aceita).
export function MobileInviteDialog({ open, onOpenChange }: MobileInviteDialogProps) {
  const invite = useMobileInvite(open);
  const uri = invite.data ? inviteUri(invite.data) : null;
  const copy = async () => {
    if (!uri) return;
    try {
      await navigator.clipboard.writeText(uri);
      toast.success("Convite copiado.");
    } catch {
      toast.error("Não foi possível copiar; selecione o texto manualmente.");
    }
  };
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="w-[calc(100%-1rem)] p-4 sm:max-w-md sm:p-6">
        <DialogHeader>
          <DialogTitle>Parear celular</DialogTitle>
          <DialogDescription>
            No app Bindnet para Android, escolha «Ler o QR do painel». O pedido chega à caixa de pedidos desta página para você aceitar.
          </DialogDescription>
        </DialogHeader>
        {invite.isError && <p className="text-sm text-destructive">Não foi possível gerar o convite.</p>}
        {uri && invite.data && (
          <div className="flex flex-col items-center gap-3">
            <BrandQr value={uri} label="QR do convite para o app" />
            <p className="text-center text-xs text-muted-foreground">
              {invite.data.channels.length} endereço(s) na rede{invite.data.gateway ? " + gateway" : ""}. Fora desta rede o celular usa o gateway.
            </p>
            <Button variant="outline" className="w-full" onClick={copy}>
              <Copy className="h-4 w-4" />
              Copiar convite
            </Button>
          </div>
        )}
      </DialogContent>
    </Dialog>
  );
}
