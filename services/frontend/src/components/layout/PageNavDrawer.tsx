import { Sheet, SheetContent, SheetHeader, SheetTitle } from "@/components/ui/sheet";
import { BrandMark } from "@/components/BrandMark";
import { PageNav } from "@/components/layout/PageNav";

interface PageNavDrawerProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

// Mesmo menu da barra lateral, em drawer, para telas < sm.
export function PageNavDrawer({ open, onOpenChange }: PageNavDrawerProps) {
  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent side="left" className="flex w-72 max-w-[85vw] flex-col overflow-y-auto p-3">
        <SheetHeader>
          <SheetTitle className="flex items-center gap-2 text-base">
            <BrandMark className="h-7 w-7" />
            Bindnet
          </SheetTitle>
        </SheetHeader>
        <div className="mt-3">
          <PageNav onNavigate={() => onOpenChange(false)} />
        </div>
      </SheetContent>
    </Sheet>
  );
}
