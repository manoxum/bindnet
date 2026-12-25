import { useState } from "react";
import { QRCodeSVG } from "qrcode.react";
import { MonitorSmartphone } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { PORTAL_HOSTNAME } from "@/lib/app-hostname";
import { wifiQrValue, type WifiCredentials } from "@/lib/wifi-qr";

// "Ecrã de convidados": QR grande do Wi-Fi para deixar aberto num tablet
// ou monitor da receção. Só existe dentro do painel autenticado - nunca é
// servido pelo portal público, porque mostra a senha da rede.
export function HotspotGuestScreenDialog({ ssid, password, open }: WifiCredentials) {
  const [visible, setVisible] = useState(false);

  return (
    <>
      <Button size="sm" variant="outline" className="w-full" onClick={() => setVisible(true)}>
        <MonitorSmartphone className="h-4 w-4" />
        Ecrã de convidados
      </Button>
      <Dialog open={visible} onOpenChange={setVisible}>
        <DialogContent className="sm:max-w-xl">
          <DialogHeader>
            <DialogTitle className="text-center text-xl sm:text-2xl">Bem-vindo! Ligue-se ao Wi-Fi</DialogTitle>
            <DialogDescription className="text-center">
              Aponte a câmara do telemóvel para o código.
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col items-center gap-4">
            <div className="max-w-full rounded-xl bg-white p-4">
              <QRCodeSVG value={wifiQrValue(ssid, password, open)} size={260} className="h-auto max-w-full" fgColor="#000000" bgColor="#ffffff" level="M" />
            </div>
            <dl className="grid w-full gap-2 text-center sm:grid-cols-2">
              <div className="rounded-lg border p-3">
                <dt className="text-xs text-muted-foreground">Rede</dt>
                <dd className="text-lg [overflow-wrap:anywhere] font-semibold">{ssid}</dd>
              </div>
              <div className="rounded-lg border p-3">
                <dt className="text-xs text-muted-foreground">Senha</dt>
                <dd className="break-all font-mono text-lg font-semibold">{open ? "sem senha" : password}</dd>
              </div>
            </dl>
            <p className="text-center text-sm text-muted-foreground">
              Recebeu um voucher? Depois de ligado, abra <strong>http://{PORTAL_HOSTNAME}</strong> para o usar.
            </p>
          </div>
        </DialogContent>
      </Dialog>
    </>
  );
}
