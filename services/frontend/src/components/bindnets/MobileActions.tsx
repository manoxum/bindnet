import { useState } from "react";
import { Download, QrCode, Radar } from "lucide-react";
import { Button } from "@/components/ui/button";
import { MobileAppDialog } from "@/components/bindnets/MobileAppDialog";
import { MobileInviteDialog } from "@/components/bindnets/MobileInviteDialog";
import { PhoneSearchDialog } from "@/components/bindnets/PhoneSearchDialog";

// Obter o app Android e parear um celular (nó que só consome este Bindnet).
export function MobileActions() {
  const [open, setOpen] = useState<"app" | "search" | "invite" | null>(null);
  const change = (next: boolean) => !next && setOpen(null);
  return (
    <>
      <Button size="sm" variant="outline" className="flex-1 sm:flex-none" onClick={() => setOpen("app")}>
        <Download className="h-4 w-4" />
        Obter o app
      </Button>
      <Button size="sm" variant="outline" className="flex-1 sm:flex-none" onClick={() => setOpen("search")}>
        <Radar className="h-4 w-4" />
        Procurar celular
      </Button>
      <Button size="sm" className="flex-1 sm:flex-none" onClick={() => setOpen("invite")}>
        <QrCode className="h-4 w-4" />
        Parear celular
      </Button>
      <MobileAppDialog open={open === "app"} onOpenChange={change} />
      {open === "search" && <PhoneSearchDialog onClose={() => setOpen(null)} />}
      <MobileInviteDialog open={open === "invite"} onOpenChange={change} />
    </>
  );
}
