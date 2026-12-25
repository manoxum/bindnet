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
    "flex h-10 items-center gap-2.5 rounded-md px-2.5 text-sm text-muted-foreground transition-colors hover:bg-muted hover:text-foreground sm:h-9",
    collapsed && "justify-center px-0",
    args.isActive && "bg-muted font-medium text-foreground [&>svg]:text-primary",
  );

// Menu das páginas internas (partilhado entre a barra lateral e o drawer do
// celular): grupos das áreas ativas, com o Início no topo.
export function PageNav({ collapsed = false, onNavigate }: PageNavProps) {
  const groups = useVisibleNavGroups();

  return (
    <nav className="flex flex-col gap-5">
      <NavLink to="/" end onClick={onNavigate} title={collapsed ? "Início" : undefined} className={linkClass(collapsed)}>
        <Home className="h-4 w-4 shrink-0" />
        {!collapsed && <span className="truncate">Início</span>}
      </NavLink>
      {groups.map((group) => (
        <div key={group.label} className="flex flex-col gap-0.5">
          {collapsed ? (
            <div className="mx-2 mb-1 h-px bg-border" aria-hidden />
          ) : (
            <span className="mb-1 px-2.5 text-xs font-medium text-muted-foreground">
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
              <Icon className="h-4 w-4 shrink-0" />
              {!collapsed && <span className="truncate">{label}</span>}
            </NavLink>
          ))}
        </div>
      ))}
    </nav>
  );
}
