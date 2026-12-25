import { useCallback, useEffect, useState } from "react";
import { Link, Outlet, useLocation } from "react-router-dom";
import { ArrowLeft, ChevronRight, LogOut, Menu, Moon, Sun } from "lucide-react";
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
import { cn } from "@/lib/utils";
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
  const title = pageHeader.title || match?.item.label || "";
  // Página de detalhe (um dispositivo, um Bindnet): o caminho leva de volta à
  // lista, e no celular o nome, que pode não caber ali, fica só no título.
  const isDetail = !!match && location.pathname !== match.item.to;

  return (
    <div className="flex h-dvh flex-col overflow-hidden bg-shell">
      <header className="z-20 flex h-14 shrink-0 items-center justify-between gap-2 border-b bg-background px-3 sm:px-4">
        <div className="flex min-w-0 items-center gap-1.5 sm:gap-2">
          {!isHome && (
            <Button variant="ghost" size="icon" className="sm:hidden" aria-label="Abrir menu" onClick={() => setDrawerOpen(true)}>
              <Menu className="h-5 w-5" />
            </Button>
          )}
          <Link to="/" aria-label="Início" className={cn("flex shrink-0 items-center gap-2", !isHome && "max-[359px]:hidden")}>
            <BrandMark className="h-8 w-8" />
            <span className="hidden text-base font-semibold tracking-tight md:inline">Bindnet</span>
          </Link>
          {!isHome && (
            <nav aria-label="Caminho" className="flex min-w-0 items-center gap-1.5 pl-1 text-sm">
              {match && (
                <span className="hidden shrink-0 items-center gap-1.5 text-muted-foreground sm:flex">
                  <ChevronRight className="h-3.5 w-3.5 opacity-60" />
                  {match.group.label}
                  <ChevronRight className="h-3.5 w-3.5 opacity-60" />
                </span>
              )}
              {isDetail && (
                <Link to={match.item.to} className="flex min-h-10 min-w-0 items-center sm:shrink-0 gap-1.5 text-muted-foreground hover:text-foreground">
                  <ArrowLeft className="h-4 w-4 shrink-0 sm:hidden" />
                  <span className="truncate">{match.item.label}</span>
                  <ChevronRight className="hidden h-3.5 w-3.5 opacity-60 sm:block" />
                </Link>
              )}
              {/* No celular vai o nome curto do menu, que cabe; o completo vem na descrição. */}
              {!isDetail && <span className="truncate text-[0.95rem] font-semibold sm:hidden">{match?.item.label ?? title}</span>}
              <span className="hidden truncate font-medium sm:inline">{title}</span>
            </nav>
          )}
        </div>
        <div className="flex shrink-0 items-center gap-0.5 sm:gap-1">
          {session?.username && (
            <span className="mr-1 hidden items-center gap-2 text-sm text-muted-foreground lg:inline-flex">
              <span className="flex h-7 w-7 items-center justify-center rounded-full bg-muted text-xs font-semibold uppercase text-foreground">
                {session.username.slice(0, 1)}
              </span>
              {session.username}
            </span>
          )}
          <NotificationBell />
          <Button variant="ghost" size="icon" onClick={toggleTheme} aria-label={theme === "dark" ? "Ativar tema claro" : "Ativar tema escuro"}>
            {theme === "dark" ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
          </Button>
          <Button variant="ghost" size="sm" className="h-10" onClick={() => logout.mutate()} aria-label="Sair">
            <LogOut className="h-4 w-4" />
            <span className="hidden sm:inline">Sair</span>
          </Button>
        </div>
      </header>
      <div className="flex min-h-0 flex-1">
      {!isHome && <PageSidebar />}
      <main className="scroll-area min-w-0 flex-1 overflow-y-auto p-4 sm:p-6 lg:px-8">
        <div key={location.pathname} className="page-enter mx-auto w-full max-w-[1400px]">
          {!isHome && title && (
            <div className="mb-5">
              <h1 className={cn("break-words text-xl font-semibold tracking-tight sm:block sm:text-2xl", !isDetail && "hidden")}>{title}</h1>
              {pageHeader.description && (
                <p className="max-w-3xl break-words text-sm leading-relaxed text-muted-foreground sm:mt-1">{pageHeader.description}</p>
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
