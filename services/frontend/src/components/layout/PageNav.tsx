import { NavLink } from "react-router-dom";
import { Home } from "lucide-react";
import { cn } from "@/lib/utils";
import { useVisibleNavGroups } from "@/hooks/useAreas";

interface PageNavProps {
  collapsed?: boolean;
  onNavigate?: () => void;
}

const linkClass = (collapsed: boolean) => (args: { isActive: boolean }) =>
  cn(
    "group relative flex h-10 items-center gap-3 rounded-lg px-2.5 text-[0.9375rem] text-muted-foreground transition-all duration-150 hover:bg-muted hover:text-foreground",
    collapsed && "justify-center px-0",
    args.isActive && "bg-primary/10 font-medium text-primary hover:bg-primary/10 hover:text-primary before:absolute before:-left-3 before:top-2 before:h-6 before:w-[3px] before:rounded-r-full before:bg-primary",
  );

// Menu das páginas internas (partilhado entre a barra lateral e o drawer do
// celular): grupos das áreas ativas, com o Início no topo.
export function PageNav({ collapsed = false, onNavigate }: PageNavProps) {
  const groups = useVisibleNavGroups();

  return (
    <nav className="flex flex-col gap-5">
      <NavLink to="/" end onClick={onNavigate} title={collapsed ? "Início" : undefined} className={linkClass(collapsed)}>
        <Home className="h-[1.125rem] w-[1.125rem] shrink-0" />
        {!collapsed && <span className="truncate">Início</span>}
      </NavLink>
      {groups.map((group) => (
        <div key={group.label} className="flex flex-col gap-0.5">
          {collapsed ? (
            <div className="mx-2 mb-1 h-px bg-border" aria-hidden />
          ) : (
            <span className="mb-1 px-2 text-xs font-semibold uppercase tracking-wider text-muted-foreground/70">
              {group.label}
            </span>
          )}
          {group.items.map(({ to, label, icon: Icon }) => (
            <NavLink
              key={to}
              to={to}
              onClick={onNavigate}
              title={collapsed ? label : undefined}
              className={linkClass(collapsed)}
            >
              <Icon className="h-[1.125rem] w-[1.125rem] shrink-0 transition-transform duration-150 group-hover:scale-110" />
              {!collapsed && <span className="truncate">{label}</span>}
            </NavLink>
          ))}
        </div>
      ))}
    </nav>
  );
}
