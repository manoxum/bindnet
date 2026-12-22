import { ArrowRight, QrCode, Ticket } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

interface PortalRedeemCardProps {
  code: string;
  onCodeChange: (code: string) => void;
  deviceReady: boolean;
  pending: boolean;
  onRedeem: () => void;
  onScan: () => void;
}

// Cartão de resgate de voucher: código digitado ou lido por QR.
export function PortalRedeemCard({ code, onCodeChange, deviceReady, pending, onRedeem, onScan }: PortalRedeemCardProps) {
  return (
    <div className="portal-reveal rounded-3xl bg-gradient-to-br from-[#c4f75c] to-[#9be34a] p-6 text-[#102017] shadow-[0_20px_60px_rgba(111,164,42,0.22)] sm:p-8" style={{ animationDelay: "190ms" }}>
      <div className="flex h-12 w-12 items-center justify-center rounded-2xl bg-[#102017] text-[#c9ff78]">
        <Ticket className="h-6 w-6" />
      </div>
      <h2 className="portal-display mt-6 text-3xl font-semibold leading-tight">Adicionar crédito</h2>
      <p className="mt-2 text-base leading-relaxed text-[#2f4a37]">Digite o código do cartão ou use a câmera para ler o QR code.</p>

      <div className="mt-6 space-y-2">
        <Label htmlFor="voucherCode" className="text-sm font-semibold text-[#243b2c]">
          Código do cartão
        </Label>
        <div className="flex gap-2">
          <Input
            id="voucherCode"
            placeholder="XXXX-XXXX-XXXX"
            value={code}
            disabled={!deviceReady}
            onChange={(event) => onCodeChange(event.target.value)}
            className="h-12 border-[#1c3526]/20 bg-white/60 px-4 font-mono text-lg font-semibold tracking-wider text-[#102017] placeholder:text-[#607363] focus-visible:border-[#102017] focus-visible:ring-[#102017]/30"
          />
          <Button
            variant="outline"
            size="icon"
            className="h-12 w-12 shrink-0 border-[#102017]/25 bg-transparent text-[#102017] hover:bg-[#102017] hover:text-[#c9ff78]"
            onClick={onScan}
            disabled={!deviceReady}
            aria-label="Ler QR code"
          >
            <QrCode className="h-5 w-5" />
          </Button>
        </div>
      </div>
      <Button onClick={onRedeem} disabled={pending || !code.trim() || !deviceReady} size="lg" className="mt-3 w-full bg-[#102017] text-[#d8ff9d] shadow-none hover:bg-[#1a3323]">
        {pending ? "Validando código…" : "Resgatar crédito"}
        {!pending && <ArrowRight className="h-[1.125rem] w-[1.125rem]" />}
      </Button>
      {!deviceReady && <p className="mt-3 text-sm leading-relaxed text-[#3f5a47]">O resgate fica disponível assim que este dispositivo for identificado.</p>}
    </div>
  );
}
