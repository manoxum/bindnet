import { Link } from "react-router-dom";
import { ArrowUpRight } from "lucide-react";
import type { NavItem } from "@/components/layout/nav-items";
import { cn } from "@/lib/utils";

// Paleta dos ícones por grupo: a cor ajuda a reconhecer a área de relance.
const tones = [
  "bg-emerald-500/12 text-emerald-600 dark:text-emerald-400",
  "bg-sky-500/12 text-sky-600 dark:text-sky-400",
  "bg-violet-500/12 text-violet-600 dark:text-violet-400",
  "bg-amber-500/12 text-amber-600 dark:text-amber-400",
  "bg-rose-500/12 text-rose-600 dark:text-rose-400",
  "bg-cyan-500/12 text-cyan-600 dark:text-cyan-400",
  "bg-slate-500/12 text-slate-600 dark:text-slate-300",
];

export function toneFor(index: number) {
  return tones[index % tones.length];
}

// Cartão do launcher: ícone colorido, nome e uma frase a explicar a função.
export function FeatureCard({ item, tone }: { item: NavItem; tone: string }) {
  const Icon = item.icon;
  return (
    <Link
      to={item.to}
      className="group relative flex items-start gap-4 rounded-xl border bg-card p-4 shadow-soft transition-all duration-200 hover:-translate-y-0.5 hover:border-primary/40 hover:shadow-elevated focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40"
    >
      <div className={cn("flex h-12 w-12 shrink-0 items-center justify-center rounded-xl transition-transform duration-200 group-hover:scale-105", tone)}>
        <Icon className="h-6 w-6" />
      </div>
      <span className="min-w-0 flex-1">
        <span className="block text-base font-semibold leading-tight">{item.label}</span>
        <span className="mt-1 line-clamp-2 block text-sm leading-snug text-muted-foreground">{item.description}</span>
      </span>
      <ArrowUpRight className="h-4 w-4 shrink-0 text-muted-foreground/0 transition-all duration-200 group-hover:text-primary" />
    </Link>
  );
}
