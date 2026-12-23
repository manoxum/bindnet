import { useCallback, useEffect, useState } from "react";
import { Link, Outlet, useLocation } from "react-router-dom";
import { ChevronRight, LogOut, Menu, Moon, Sun } from "lucide-react";
import { NotificationBell } from "@/components/layout/NotificationBell";
import { startRelay } from "@/lib/relay";
import { BrandMark } from "@/components/BrandMark";
import { Button } from "@/components/ui/button";
import { matchNav } from "@/components/layout/nav-match";
import { PageNavDrawer } from "@/components/layout/PageNavDrawer";
import { OperationsFeedback } from "@/components/tasks/OperationsFeedback";
import { useVpnDiscoveryOperation } from "@/components/tasks/useVpnDiscoveryOperation";
import { PageSidebar } from "@/components/layout/PageSidebar";
import { useLogout, useSession } from "@/hooks/useAuth";
import { useTheme } from "@/hooks/useTheme";
import type { PageHeaderData, SetPageHeader } from "@/hooks/usePageHeader";

// Shell do painel. No Início a navegação é o launcher (sem menu lateral);
// nas páginas internas aparece a barra lateral (drawer no celular). O
// cabeçalho leva a marca (volta ao início), o caminho «Grupo › Página» e
// as ações da sessão. Só o <main> rola.
export function AppLayout() {
  useVpnDiscoveryOperation();
  // Retoma as partilhas de ficheiros guardadas (sobrevivem a recarregar a página).
  useEffect(() => startRelay(), []);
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
    <div className="flex h-screen flex-col overflow-hidden bg-shell">
      <header className="z-20 flex h-16 shrink-0 items-center justify-between gap-3 border-b bg-background/85 px-4 backdrop-blur-md sm:px-6">
        <div className="flex min-w-0 items-center gap-3">
          {!isHome && (
            <Button variant="ghost" size="icon" className="sm:hidden" aria-label="Abrir menu" onClick={() => setDrawerOpen(true)}>
              <Menu className="h-5 w-5" />
            </Button>
          )}
          <Link to="/" aria-label="Início" className="flex shrink-0 items-center gap-2">
            <BrandMark className="h-10 w-10 transition-transform duration-300 hover:rotate-6" />
            <span className="hidden text-lg font-semibold tracking-tight md:inline">Bindnet</span>
          </Link>
          {!isHome && (
            <>
              <ChevronRight className="hidden h-4 w-4 shrink-0 text-muted-foreground sm:block" />
              {Icon && (
                <div className="hidden h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary sm:flex">
                  <Icon className="h-[1.125rem] w-[1.125rem]" />
                </div>
              )}
              <div className="min-w-0">
                {match && <p className="hidden truncate text-xs font-medium uppercase leading-tight tracking-wide text-muted-foreground sm:block">{match.group.label}</p>}
                <p className="truncate text-base font-semibold leading-tight">{title}</p>
              </div>
            </>
          )}
        </div>
        <div className="flex shrink-0 items-center gap-2">
          {session?.username && (
            <span className="hidden items-center gap-2 rounded-full border bg-background py-1 pl-1 pr-3 text-sm lg:inline-flex">
              <span className="flex h-7 w-7 items-center justify-center rounded-full bg-primary/10 text-xs font-semibold uppercase text-primary">
                {session.username.slice(0, 1)}
              </span>
              {session.username}
            </span>
          )}
          <NotificationBell />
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
      <main className="scroll-area flex-1 overflow-y-auto p-4 sm:p-6 lg:p-8">
        <div key={location.pathname} className="page-enter mx-auto w-full max-w-[1400px]">
          {!isHome && title && (
            <div className="mb-6">
              <h1 className="text-2xl font-semibold tracking-tight sm:text-[1.75rem]">{title}</h1>
              {pageHeader.description && (
                <p className="mt-1.5 max-w-3xl text-[0.95rem] leading-relaxed text-muted-foreground">{pageHeader.description}</p>
              )}
            </div>
          )}
          <Outlet context={setHeader} />
        </div>
      </main>
      </div>
      {!isHome && <PageNavDrawer open={drawerOpen} onOpenChange={setDrawerOpen} />}
      <OperationsFeedback />
    </div>
  );
}
