import { useCallback, useState } from "react";
import { Link, Outlet, useLocation } from "react-router-dom";
import { ChevronRight, LogOut, Menu, Moon, Sun } from "lucide-react";
import { BrandMark } from "@/components/BrandMark";
import { Button } from "@/components/ui/button";
import { matchNav } from "@/components/layout/nav-match";
import { PageNavDrawer } from "@/components/layout/PageNavDrawer";
import { PageSidebar } from "@/components/layout/PageSidebar";
import { useLogout, useSession } from "@/hooks/useAuth";
import { useTheme } from "@/hooks/useTheme";
import type { PageHeaderData, SetPageHeader } from "@/hooks/usePageHeader";

// Shell do painel. No Início a navegação é o launcher (sem menu lateral);
// nas páginas internas aparece a barra lateral (drawer no celular). O
// cabeçalho leva a marca (volta ao início), o caminho «Grupo › Página» e
// as ações da sessão. Só o <main> rola.
export function AppLayout() {
  const { data: session } = useSession();
  const logout = useLogout();
  const { theme, toggleTheme } = useTheme();
  const location = useLocation();
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [pageHeader, setPageHeader] = useState<PageHeaderData>({ title: "" });

  const setHeader = useCallback<SetPageHeader>((header) => {
    setPageHeader((current) =>
      current.title === header.title && current.description === header.description ? current : header,
    );
  }, []);
  const isHome = location.pathname === "/";
  const match = matchNav(location.pathname);
  const Icon = match?.item.icon;
  const title = pageHeader.title || match?.item.label || "";

  return (
    <div className="flex h-screen flex-col overflow-hidden bg-muted/30">
      <header className="flex h-14 shrink-0 items-center justify-between gap-3 border-b bg-background px-4 sm:px-6">
        <div className="flex min-w-0 items-center gap-3">
          {!isHome && (
            <Button variant="ghost" size="icon" className="sm:hidden" aria-label="Abrir menu" onClick={() => setDrawerOpen(true)}>
              <Menu className="h-5 w-5" />
            </Button>
          )}
          <Link to="/" aria-label="Início" className="flex shrink-0 items-center gap-2">
            <BrandMark className="h-9 w-9" />
            <span className="hidden font-semibold md:inline">Bindnet</span>
          </Link>
          {!isHome && (
            <>
              <ChevronRight className="hidden h-4 w-4 shrink-0 text-muted-foreground sm:block" />
              {Icon && (
                <div className="hidden h-8 w-8 shrink-0 items-center justify-center rounded-md bg-primary/10 text-primary sm:flex">
                  <Icon className="h-4 w-4" />
                </div>
              )}
              <div className="min-w-0">
                {match && <p className="hidden truncate text-xs leading-tight text-muted-foreground sm:block">{match.group.label}</p>}
                <h1 className="truncate text-sm font-semibold leading-tight">{title}</h1>
              </div>
            </>
          )}
        </div>
        <div className="flex shrink-0 items-center gap-2">
          {session?.username && <span className="hidden text-sm lg:inline">{session.username}</span>}
          <Button variant="ghost" size="sm" onClick={toggleTheme} aria-label={theme === "dark" ? "Ativar tema claro" : "Ativar tema escuro"}>
            {theme === "dark" ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
          </Button>
          <Button variant="ghost" size="sm" onClick={() => logout.mutate()} aria-label="Sair">
            <LogOut className="h-4 w-4 sm:mr-2" />
            <span className="hidden sm:inline">Sair</span>
          </Button>
        </div>
      </header>
      <div className="flex flex-1 overflow-hidden">
      {!isHome && <PageSidebar />}
      <main className="scroll-area flex-1 overflow-y-auto p-4 sm:p-6">
        {!isHome && pageHeader.description && (
          <p className="mb-4 text-sm text-muted-foreground">{pageHeader.description}</p>
        )}
        <div className="page-enter">
          <Outlet context={setHeader} />
        </div>
      </main>
      </div>
      {!isHome && <PageNavDrawer open={drawerOpen} onOpenChange={setDrawerOpen} />}
    </div>
  );
}
