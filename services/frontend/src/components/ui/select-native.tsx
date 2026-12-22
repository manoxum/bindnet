import * as React from "react";
import { cn } from "@/lib/utils";

// Select nativo (em vez de @radix-ui/react-select) - suficiente para os
// dropdowns simples deste painel e evita mais uma dependência.
export type SelectNativeProps = React.SelectHTMLAttributes<HTMLSelectElement>;

const SelectNative = React.forwardRef<HTMLSelectElement, SelectNativeProps>(
  ({ className, children, ...props }, ref) => (
    <select
      ref={ref}
      className={cn(
        "flex h-10 w-full rounded-lg border border-input bg-background px-3 py-1 text-sm shadow-soft transition-all hover:border-foreground/25 focus-visible:outline-none focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-ring/25 disabled:cursor-not-allowed disabled:opacity-50",
        className,
      )}
      {...props}
    >
      {children}
    </select>
  ),
);
SelectNative.displayName = "SelectNative";

export { SelectNative };
