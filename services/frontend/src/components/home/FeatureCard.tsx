import { Link } from "react-router-dom";
import type { NavItem } from "@/components/layout/nav-items";
import { cn } from "@/lib/utils";

// Paleta dos ícones por grupo: no launcher, a cor ajuda a reconhecer a área de relance.
const tones = [
  "bg-emerald-500/15 text-emerald-600 dark:text-emerald-400",
  "bg-sky-500/15 text-sky-600 dark:text-sky-400",
  "bg-violet-500/15 text-violet-600 dark:text-violet-400",
  "bg-amber-500/15 text-amber-600 dark:text-amber-400",
  "bg-rose-500/15 text-rose-600 dark:text-rose-400",
  "bg-cyan-500/15 text-cyan-600 dark:text-cyan-400",
  "bg-slate-500/15 text-slate-600 dark:text-slate-300",
];

export function toneFor(index: number) {
  return tones[index % tones.length];
}

// Tile de launcher: ícone grande ao centro, nome e área por baixo; a
// descrição fica como dica (title) para manter a grelha compacta.
export function FeatureCard({ item, group, tone }: { item: NavItem; group: string; tone: string }) {
  const Icon = item.icon;
  return (
    <Link
      to={item.to}
      title={`${group} · ${item.description}`}
      className="group flex flex-col items-center gap-3 rounded-2xl px-3 py-4 text-center transition hover:bg-accent/60 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
    >
      <div
        className={cn(
          "flex h-16 w-16 items-center justify-center rounded-2xl transition group-hover:scale-105 sm:h-20 sm:w-20 sm:rounded-3xl",
          tone,
        )}
      >
        <Icon className="h-8 w-8 sm:h-10 sm:w-10" />
      </div>
      <span className="min-w-0">
        <span className="line-clamp-2 text-sm font-medium leading-tight sm:text-base">{item.label}</span>
        <span className="mt-1 block truncate text-xs leading-tight text-muted-foreground">{group}</span>
      </span>
    </Link>
  );
}
