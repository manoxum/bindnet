import { useState } from "react";
import { Cloud, Copy, Router, Wifi } from "lucide-react";
import { toast } from "sonner";
import { BrandQr } from "@/components/BrandQr";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { useMobileApp, type MobileAppChannel } from "@/lib/mobileApp";

const icons = { gateway: Cloud, lan: Router, portal: Wifi };

const hints: Record<MobileAppChannel["kind"], string> = {
  gateway: "Funciona em qualquer rede, também com dados móveis.",
  lan: "O celular tem de estar na mesma rede deste computador.",
  portal: "O celular tem de estar no Wi-Fi do Bindnet ou usar o DNS dele.",
};

interface MobileAppDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

// QR para descarregar o APK deste Bindnet, por qualquer dos canais dele.
export function MobileAppDialog({ open, onOpenChange }: MobileAppDialogProps) {
  const app = useMobileApp(open);
  const [selected, setSelected] = useState<string | null>(null);
  const channels = app.data?.channels ?? [];
  const channel = channels.find((item) => item.url === selected) ?? channels[0];

  const copy = async () => {
    if (!channel) return;
    try {
      await navigator.clipboard.writeText(channel.url);
      toast.success("Endereço copiado.");
    } catch {
      toast.error("Não foi possível copiar; selecione o endereço manualmente.");
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="w-[calc(100%-1rem)] p-4 sm:max-w-md sm:p-6">
        <DialogHeader>
          <DialogTitle>Obter o app Android</DialogTitle>
          <DialogDescription>
            Aponte a câmara do celular para o QR. O Android pede autorização para instalar apps deste navegador.
          </DialogDescription>
        </DialogHeader>
        {app.isError && <p className="text-sm text-destructive">Não foi possível obter os endereços.</p>}
        {app.data && !app.data.available && (
          <p className="text-sm text-muted-foreground">Esta instalação do Bindnet não traz o app Android.</p>
        )}
        {app.data?.available && channel && (
          <div className="flex flex-col items-center gap-3">
            <div className="flex flex-wrap justify-center gap-2" role="group" aria-label="Canal da descarga">
              {channels.map((item) => {
                const Icon = icons[item.kind];
                const active = item.url === channel.url;
                return (
                  <Button key={item.url} size="sm" variant={active ? "default" : "outline"} aria-pressed={active} onClick={() => setSelected(item.url)}>
                    <Icon className="h-4 w-4" />
                    {item.label}
                  </Button>
                );
              })}
            </div>
            <BrandQr value={channel.url} label="QR para descarregar o app" />
            <p className="text-center text-sm text-muted-foreground">{hints[channel.kind]}</p>
            <p className="w-full break-all text-center font-mono text-xs">{channel.url}</p>
            <p className="text-xs text-muted-foreground">
              Versão {app.data.version} · {(app.data.size / 1048576).toFixed(1)} MB
            </p>
            <Button variant="outline" className="w-full" onClick={copy}>
              <Copy className="h-4 w-4" />
              Copiar endereço
            </Button>
          </div>
        )}
      </DialogContent>
    </Dialog>
  );
}
