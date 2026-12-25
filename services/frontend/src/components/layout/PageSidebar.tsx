import { useState } from "react";
import { PanelLeftClose, PanelLeftOpen } from "lucide-react";
import { cn } from "@/lib/utils";
import { PageNav } from "@/components/layout/PageNav";

const STORAGE_KEY = "bindnet-sidebar-collapsed";

// Barra lateral das páginas internas (>= sm). No Início não aparece: lá a
// navegação é o launcher. Pode ser encolhida a só ícones (lembrado no browser).
export function PageSidebar() {
  const [collapsed, setCollapsed] = useState(() => {
    const stored = localStorage.getItem(STORAGE_KEY);
    // Sem escolha guardada, abaixo de lg começa encolhida para dar largura à página.
    return stored === null ? window.innerWidth < 1024 : stored === "1";
  });

  function toggle() {
    setCollapsed((current) => {
      localStorage.setItem(STORAGE_KEY, current ? "0" : "1");
      return !current;
    });
  }

  return (
    <aside
      className={cn(
        "hidden shrink-0 flex-col border-r bg-background transition-[width] duration-200 ease-out sm:flex",
        collapsed ? "w-16" : "w-60",
      )}
    >
      <div className="scroll-area flex-1 overflow-y-auto p-3">
        <PageNav collapsed={collapsed} />
      </div>
      <button
        type="button"
        onClick={toggle}
        className="flex h-11 items-center justify-center gap-2 border-t text-sm text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
        aria-label={collapsed ? "Expandir menu" : "Encolher menu"}
      >
        {collapsed ? <PanelLeftOpen className="h-4 w-4" /> : <PanelLeftClose className="h-4 w-4" />}
        {!collapsed && "Encolher"}
      </button>
    </aside>
  );
}
