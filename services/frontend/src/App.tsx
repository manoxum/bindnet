import { lazy, Suspense } from "react";
import { Network, ShieldAlert } from "lucide-react";
import { cn } from "@/lib/utils";
import { appSurfaceForHostname, effectiveHostname } from "@/lib/app-hostname";

// Cada domínio carrega apenas a sua superfície. Além de impedir que o
// pathname escolha entre portal e administração, os imports dinâmicos
// mantêm as telas administrativas fora do bundle inicial do portal.
const AdminApp = lazy(() => import("@/apps/AdminApp"));
const PortalApp = lazy(() => import("@/apps/PortalApp"));

// O portal é sempre escuro; o painel segue o tema escolhido.
function AppLoading({ portal }: { portal: boolean }) {
  return (
    <div className={cn("flex min-h-dvh items-center justify-center", portal ? "bg-[#06120f] text-[#e9fff6]" : "bg-shell text-muted-foreground")}>
      <div className="flex items-center gap-3 text-sm font-medium">
        <Network className="h-5 w-5 animate-pulse text-primary" />
        Carregando Bindnet…
      </div>
    </div>
  );
}

function UnsupportedHost() {
  return (
    <main className="flex min-h-dvh items-center justify-center bg-[#0a1220] p-4 text-[#e8eef8]">
      <div className="max-w-md rounded-2xl border border-white/10 bg-white/[0.04] p-6 text-center sm:p-8">
        <ShieldAlert className="mx-auto h-9 w-9 text-amber-300" />
        <h1 className="mt-4 text-xl font-semibold">Endereço Bindnet não reconhecido</h1>
        <p className="mt-2 text-sm leading-6 text-slate-400">
          Use bindnet.local.com para o portal cativo ou admin.bindnet.local.com para a área administrativa.
        </p>
      </div>
    </main>
  );
}

export default function App() {
  const surface = appSurfaceForHostname(effectiveHostname());

  if (surface === "unknown") return <UnsupportedHost />;

  const SurfaceApp = surface === "portal" ? PortalApp : AdminApp;
  return (
    <Suspense fallback={<AppLoading portal={surface === "portal"} />}>
      <SurfaceApp />
    </Suspense>
  );
}
