import { useState } from "react";
import { QRCodeSVG } from "qrcode.react";
import { Download } from "lucide-react";
import { Button, buttonVariants } from "@/components/ui/button";
import { PORTAL_HOSTNAME } from "@/lib/app-hostname";

type Target = "page" | "android" | "ios";

const targetLabels: Record<Target, string> = {
  page: "Página com instruções",
  android: "Android (.crt)",
  ios: "iPhone / iPad (perfil)",
};

interface CaMobileQrPanelProps {
  /** CA de outro Bindnet: o QR aponta direto para ela. */
  caUrl?: string;
  downloadUrl: string;
}

// URLs que o telemóvel abre ao ler o QR. Usa HTTP de propósito: o
// telemóvel ainda não confia na CA, então HTTPS daria aviso antes de a
// conseguir instalar. O nome do portal resolve no Wi-Fi/LAN do Bindnet.
function targetUrl(target: Target): string {
  const base = `http://${PORTAL_HOSTNAME}`;
  if (target === "android") return `${base}/api/mesh/ca`;
  if (target === "ios") return `${base}/api/mesh/ca.mobileconfig`;
  return `${base}/ca`;
}

export function CaMobileQrPanel({ caUrl, downloadUrl }: CaMobileQrPanelProps) {
  const [target, setTarget] = useState<Target>("page");
  const url = caUrl ?? targetUrl(target);

  return (
    <div className="flex flex-col gap-4 sm:flex-row sm:items-start">
      <div className="mx-auto shrink-0 rounded-lg border bg-white p-3 sm:mx-0">
        <QRCodeSVG value={url} size={176} fgColor="#000000" bgColor="#ffffff" level="M" />
      </div>
      <div className="min-w-0 space-y-3 text-sm text-muted-foreground">
        <p>Aponte a câmara do telemóvel para o QR. Ele precisa de estar no Wi-Fi do Bindnet (ou a usar o seu DNS).</p>
        {!caUrl && (
          <div className="flex flex-wrap gap-2">
            {(Object.keys(targetLabels) as Target[]).map((key) => (
              <Button key={key} size="sm" variant={target === key ? "default" : "outline"} onClick={() => setTarget(key)}>
                {targetLabels[key]}
              </Button>
            ))}
          </div>
        )}
        <p className="break-all font-mono text-xs">{url}</p>
        <p>
          <strong>Android:</strong> Definições &gt; Segurança &gt; Encriptação e credenciais &gt; Instalar certificado
          &gt; Certificado de CA.
        </p>
        <p>
          <strong>iOS:</strong> abra no Safari, instale o perfil em Definições e ative a confiança total em Geral &gt;
          Acerca &gt; Definições de confiança em certificados.
        </p>
        <a href={downloadUrl} download className={buttonVariants({ variant: "outline" })}>
          <Download className="mr-2 h-4 w-4" />
          Baixar CA
        </a>
      </div>
    </div>
  );
}
