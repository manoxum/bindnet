import { useEffect, useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "react-router-dom";
import { AlertTriangle, Bell, BellOff, BellRing, CheckCircle2, CheckCheck, FolderOpen, Handshake, Info, Network, Trash2, type LucideIcon } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { api } from "@/lib/api";
import { cn } from "@/lib/utils";

interface NotificationItem {
  id: number;
  kind: "mesh" | "pairing" | "files" | "system" | string;
  title: string;
  message: string;
  link: string;
  createdAt: string;
  read: boolean;
}

interface Feed {
  items: NotificationItem[];
  unread: number;
}

const KINDS: Record<string, { icon: LucideIcon; label: string }> = {
  mesh: { icon: Network, label: "Malha" },
  pairing: { icon: Handshake, label: "Emparelhamento" },
  files: { icon: FolderOpen, label: "Ficheiros" },
  system: { icon: Info, label: "Sistema" },
};

type Tone = "ok" | "warn" | "info";
const TONES: Record<Tone, string> = {
  ok: "bg-emerald-500/12 text-emerald-600 dark:text-emerald-400",
  warn: "bg-amber-500/14 text-amber-600 dark:text-amber-400",
  info: "bg-primary/10 text-primary",
};

// Os títulos vêm do servidor com um emoji à frente (✅, 📡, ⚠️…). Aqui o emoji
// deixa de ser texto: vira o tom e o ícone do cartão, e o título fica limpo.
function parse(item: NotificationItem): { title: string; tone: Tone; icon: LucideIcon } {
  const match = item.title.match(/^(\p{Extended_Pictographic}\uFE0F?)\s*/u);
  const emoji = match?.[1] ?? "";
  const tone: Tone = /✅|🟢|📨|📥|🤝|🔗|➕/u.test(emoji) ? "ok" : /📡|⚠|🔴|❌|🛑|➖|🔌/u.test(emoji) ? "warn" : "info";
  const base = KINDS[item.kind]?.icon ?? Info;
  return { title: match ? item.title.slice(match[0].length) : item.title, tone, icon: tone === "ok" && item.kind === "system" ? CheckCircle2 : tone === "warn" && item.kind === "system" ? AlertTriangle : base };
}

function ago(iso: string) {
  const seconds = Math.max(0, (Date.now() - new Date(iso).getTime()) / 1000);
  if (seconds < 45) return "agora";
  if (seconds < 3600) return `há ${Math.round(seconds / 60)} min`;
  if (seconds < 86400) return `há ${Math.round(seconds / 3600)} h`;
  return new Date(iso).toLocaleDateString("pt-PT", { day: "numeric", month: "short" });
}

function dayLabel(iso: string) {
  const day = new Date(iso);
  const today = new Date();
  const diff = Math.round((new Date(today.getFullYear(), today.getMonth(), today.getDate()).getTime() - new Date(day.getFullYear(), day.getMonth(), day.getDate()).getTime()) / 86400000);
  if (diff <= 0) return "Hoje";
  if (diff === 1) return "Ontem";
  return day.toLocaleDateString("pt-PT", { weekday: "long", day: "numeric", month: "long" });
}

// Sino do painel: mostra os eventos da malha, do emparelhamento e dos
// ficheiros. Novos eventos aparecem como aviso no ecrã e, com a permissão do
// browser, como notificação do sistema quando a aba está em segundo plano.
export function NotificationBell() {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const [open, setOpen] = useState(false);
  const [filter, setFilter] = useState("all");
  // Os por ler ficam destacados enquanto a gaveta está aberta; só são marcados ao fechar.
  const [seenOnOpen, setSeenOnOpen] = useState<Set<number>>(new Set());
  const lastSeen = useRef<number | null>(null);
  const feed = useQuery<Feed>({ queryKey: ["notifications"], queryFn: () => api.get("/notifications?limit=50"), refetchInterval: 4_000 });
  const refresh = () => queryClient.invalidateQueries({ queryKey: ["notifications"] });
  const markRead = useMutation({ mutationFn: () => api.post("/notifications/read", {}), onSuccess: refresh });
  const clear = useMutation({ mutationFn: () => api.del("/notifications"), onSuccess: refresh });

  const items = feed.data?.items ?? [];
  const unread = feed.data?.unread ?? 0;

  // Novidades desde a última leitura (a primeira carga não avisa nada).
  useEffect(() => {
    if (!feed.data) return;
    const newest = items.length > 0 ? items[0].id : 0;
    if (lastSeen.current === null) {
      lastSeen.current = newest;
      return;
    }
    const fresh = items.filter((item) => item.id > (lastSeen.current ?? 0) && !item.read).reverse();
    lastSeen.current = Math.max(newest, lastSeen.current);
    for (const item of fresh) {
      const { title, tone } = parse(item);
      const show = tone === "ok" ? toast.success : tone === "warn" ? toast.warning : toast;
      show(title, { description: item.message, action: item.link ? { label: "Abrir", onClick: () => navigate(item.link) } : undefined });
      if (document.hidden && "Notification" in window && Notification.permission === "granted") {
        new Notification(title, { body: item.message, tag: `bindnet-${item.id}` });
      }
    }
  }, [feed.data, items, navigate]);

  const toggle = (next: boolean) => {
    setOpen(next);
    if (next) {
      setSeenOnOpen(new Set(items.filter((item) => !item.read).map((item) => item.id)));
    } else if (unread > 0) {
      markRead.mutate();
    }
  };

  const askPermission = async () => {
    const result = await Notification.requestPermission();
    toast[result === "granted" ? "success" : "error"](result === "granted" ? "Notificações do sistema ativadas." : "Permissão negada pelo browser.");
  };

  const canAsk = "Notification" in window && Notification.permission === "default";
  const isNew = (item: NotificationItem) => !item.read || seenOnOpen.has(item.id);
  const shown = items.filter((item) => filter === "all" || (filter === "new" ? isNew(item) : item.kind === filter));
  const groups = shown.reduce<{ label: string; items: NotificationItem[] }[]>((acc, item) => {
    const label = dayLabel(item.createdAt);
    const last = acc[acc.length - 1];
    if (last?.label === label) last.items.push(item);
    else acc.push({ label, items: [item] });
    return acc;
  }, []);
  const kinds = Array.from(new Set(items.map((item) => item.kind))).filter((kind) => kind in KINDS);

  return (
    <>
      <Button variant="ghost" size="sm" className="relative" aria-label={unread > 0 ? `${unread} notificações por ler` : "Notificações"} onClick={() => toggle(true)}>
        {unread > 0 ? <BellRing className="h-4 w-4 text-primary" /> : <Bell className="h-4 w-4" />}
        {unread > 0 && (
          <span className="absolute -right-0.5 -top-0.5 flex h-4 min-w-4 items-center justify-center rounded-full bg-primary px-1 text-[10px] font-semibold text-primary-foreground">
            {unread > 99 ? "99+" : unread}
          </span>
        )}
      </Button>
      <Sheet open={open} onOpenChange={toggle}>
        <SheetContent side="right" className="flex w-full flex-col gap-0 p-0 sm:max-w-[26rem]">
          <SheetHeader className="space-y-1 px-5 pb-3 pt-5 pr-12 text-left">
            <SheetTitle className="text-base">Notificações</SheetTitle>
            <SheetDescription className="text-xs">{unread > 0 ? `${unread} por ler` : "Tudo em dia"} · malha, ficheiros e alertas</SheetDescription>
          </SheetHeader>
          {items.length > 0 && (
            <div className="flex items-center gap-2 px-5 pb-3">
              <Tabs value={filter} onValueChange={setFilter} className="min-w-0 flex-1">
                <TabsList className="h-8 w-full justify-start overflow-x-auto">
                  <TabsTrigger value="all" className="text-xs">Todas</TabsTrigger>
                  <TabsTrigger value="new" className="text-xs">Por ler</TabsTrigger>
                  {kinds.map((kind) => (
                    <TabsTrigger key={kind} value={kind} className="text-xs">{KINDS[kind].label}</TabsTrigger>
                  ))}
                </TabsList>
              </Tabs>
            </div>
          )}
          {canAsk && (
            <button type="button" onClick={askPermission} className="mx-5 mb-3 flex items-center gap-2.5 rounded-lg bg-primary/8 px-3 py-2 text-left text-xs text-muted-foreground transition-colors hover:bg-primary/12">
              <BellRing className="h-4 w-4 shrink-0 text-primary" />
              <span><span className="font-medium text-foreground">Ativar avisos do sistema</span> para saber de novidades com a aba em segundo plano.</span>
            </button>
          )}
          <div className="flex-1 overflow-y-auto border-t px-3 py-2">
            {shown.length === 0 && (
              <div className="flex h-full flex-col items-center justify-center gap-2 py-16 text-center text-muted-foreground">
                <BellOff className="h-8 w-8 opacity-40" />
                <p className="text-sm">{items.length === 0 ? "Sem notificações" : "Nada neste filtro"}</p>
                <p className="max-w-[16rem] text-xs opacity-80">{items.length === 0 ? "Aqui aparecem os eventos da malha, dos emparelhamentos e dos ficheiros." : "Experimente outro separador."}</p>
              </div>
            )}
            {groups.map((group) => (
              <section key={group.label} className="mb-2">
                <h3 className="sticky top-0 z-10 bg-background/90 px-2 py-1.5 text-[11px] font-medium uppercase tracking-wide text-muted-foreground backdrop-blur">{group.label}</h3>
                <ul className="space-y-0.5">
                  {group.items.map((item) => {
                    const { title, tone, icon: Icon } = parse(item);
                    const fresh = isNew(item);
                    return (
                      <li key={item.id}>
                        <button
                          type="button"
                          disabled={!item.link}
                          onClick={() => {
                            toggle(false);
                            if (item.link) navigate(item.link);
                          }}
                          className="group relative flex w-full items-start gap-3 rounded-lg px-2 py-2.5 text-left transition-colors enabled:hover:bg-muted/60 disabled:cursor-default"
                        >
                          <span className={cn("mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-full", TONES[tone])}>
                            <Icon className="h-4 w-4" />
                          </span>
                          <span className="min-w-0 flex-1">
                            <span className="flex items-baseline justify-between gap-2">
                              <span className={cn("truncate text-sm", fresh ? "font-semibold" : "font-medium text-foreground/90")}>{title}</span>
                              <span className="shrink-0 text-[11px] text-muted-foreground">{ago(item.createdAt)}</span>
                            </span>
                            <span className="mt-0.5 line-clamp-2 block text-xs leading-relaxed text-muted-foreground">{item.message}</span>
                          </span>
                          {fresh && <span className="absolute right-2 top-9 h-1.5 w-1.5 rounded-full bg-primary" aria-label="Por ler" />}
                        </button>
                      </li>
                    );
                  })}
                </ul>
              </section>
            ))}
          </div>
          {items.length > 0 && (
            <div className="flex items-center justify-between border-t px-4 py-2.5">
              <Button size="sm" variant="ghost" className="h-8 text-xs" onClick={() => { markRead.mutate(); setSeenOnOpen(new Set()); }} disabled={unread === 0}>
                <CheckCheck className="h-4 w-4" />
                Marcar como lidas
              </Button>
              <Button size="sm" variant="ghost" className="h-8 text-xs text-muted-foreground hover:text-destructive" onClick={() => clear.mutate()}>
                <Trash2 className="h-4 w-4" />
                Limpar tudo
              </Button>
            </div>
          )}
        </SheetContent>
      </Sheet>
    </>
  );
}
