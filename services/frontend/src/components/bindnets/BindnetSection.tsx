import type { ReactNode } from "react";

interface BindnetSectionProps {
  title: string;
  description: string;
  count: number;
  actions: ReactNode;
  children: ReactNode;
}

// Título, contagem e ações de um grupo da página (servidores, celulares).
export function BindnetSection({ title, description, count, actions, children }: BindnetSectionProps) {
  return (
    <section className="space-y-4">
      <div className="flex flex-col gap-3 lg:flex-row lg:items-end lg:justify-between">
        <div className="min-w-0">
          <h2 className="flex items-center gap-2 text-lg font-semibold tracking-tight">
            {title}
            {count > 0 && <span className="rounded-full bg-muted px-2 py-0.5 text-xs font-medium tabular-nums text-muted-foreground">{count}</span>}
          </h2>
          <p className="text-sm text-muted-foreground">{description}</p>
        </div>
        <div className="flex flex-wrap items-center gap-2 lg:shrink-0 lg:flex-nowrap">{actions}</div>
      </div>
      {children}
    </section>
  );
}
