import { QRCodeSVG } from "qrcode.react";
import { Copy } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";

interface FileQrDialogProps {
  title: string;
  description: string;
  url: string | null;
  onClose: () => void;
}

// QR + link copiável para abrir num telemóvel da mesma rede.
export function FileQrDialog({ title, description, url, onClose }: FileQrDialogProps) {
  const copy = async () => {
    if (!url) return;
    try {
      await navigator.clipboard.writeText(url);
      toast.success("Link copiado.");
    } catch {
      toast.error("Não foi possível copiar; selecione o link manualmente.");
    }
  };
  return (
    <Dialog open={url !== null} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-sm">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>{description}</DialogDescription>
        </DialogHeader>
        {url && (
          <div className="flex flex-col items-center gap-3">
            <div className="rounded-lg bg-white p-3">
              <QRCodeSVG value={url} size={200} fgColor="#000000" bgColor="#ffffff" level="M" />
            </div>
            <p className="w-full break-all rounded-md bg-muted p-2 font-mono text-xs">{url}</p>
            <Button variant="outline" className="w-full" onClick={copy}>
              <Copy className="h-4 w-4" />
              Copiar link
            </Button>
          </div>
        )}
      </DialogContent>
    </Dialog>
  );
}
