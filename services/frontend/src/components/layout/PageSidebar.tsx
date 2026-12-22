import { useState } from "react";
import { PanelLeftClose, PanelLeftOpen } from "lucide-react";
import { cn } from "@/lib/utils";
import { PageNav } from "@/components/layout/PageNav";

const STORAGE_KEY = "bindnet-sidebar-collapsed";

// Barra lateral das páginas internas (>= sm). No Início não aparece: lá a
// navegação é o launcher. Pode ser encolhida a só ícones (lembrado no browser).
export function PageSidebar() {
  const [collapsed, setCollapsed] = useState(() => localStorage.getItem(STORAGE_KEY) === "1");

  function toggle() {
    setCollapsed((current) => {
      localStorage.setItem(STORAGE_KEY, current ? "0" : "1");
      return !current;
    });
  }

  return (
    <aside
      className={cn(
        "hidden shrink-0 flex-col border-r bg-background transition-[width] duration-200 sm:flex",
        collapsed ? "w-14" : "w-56",
      )}
    >
      <div className="scroll-area flex-1 overflow-y-auto p-2">
        <PageNav collapsed={collapsed} />
      </div>
      <button
        type="button"
        onClick={toggle}
        className="flex h-10 items-center justify-center gap-2 border-t text-xs text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
        aria-label={collapsed ? "Expandir menu" : "Encolher menu"}
      >
        {collapsed ? <PanelLeftOpen className="h-4 w-4" /> : <PanelLeftClose className="h-4 w-4" />}
        {!collapsed && "Encolher"}
      </button>
    </aside>
  );
}
