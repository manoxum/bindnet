import * as React from "react";
import { cn } from "@/lib/utils";

// Barra de progresso do painel de operações (mesma API do Progress do
// kaxafirme-deploy: cor do indicador por prop, sem o vermelho a 100%).
export interface TaskProgressProps extends React.HTMLAttributes<HTMLDivElement> {
  value: number;
  indicatorClassName?: string;
}

export function Progress({ value, className, indicatorClassName, ...props }: TaskProgressProps) {
  const clamped = Math.min(100, Math.max(0, value || 0));
  return (
    <div role="progressbar" aria-valuemin={0} aria-valuemax={100} aria-valuenow={clamped} className={cn("relative h-4 w-full overflow-hidden rounded-full bg-muted", className)} {...props}>
      <div className={cn("h-full rounded-full bg-primary transition-all", indicatorClassName)} style={{ width: `${clamped}%` }} />
    </div>
  );
}
