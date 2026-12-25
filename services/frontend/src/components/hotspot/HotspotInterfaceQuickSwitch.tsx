import { useEffect, useRef, useState } from "react";
import { Check, ChevronDown, type LucideIcon } from "lucide-react";
import { cn } from "@/lib/utils";

export interface InterfaceQuickSwitchOption {
  value: string;
  label: string;
}

interface HotspotInterfaceQuickSwitchProps {
  icon: LucideIcon;
  label: string;
  value: string;
  // Texto mostrado no card fechado quando difere do "value" cru (ex.:
  // "auto (eth0)" combinando o valor configurado com o resolvido pelo
  // worker) - o "value" em si continua sendo o que value casa contra
  // "options" para destacar a selecao atual e decidir se mudou.
  displayValue?: string;
  options: InterfaceQuickSwitchOption[];
  onChange: (value: string) => void;
  disabled?: boolean;
}

// Card compacto (mesmo visual de ConfigItem em HotspotSummaryCard) que
// vira um dropdown ao clicar, para trocar a interface Wi-Fi/de internet
// direto do resumo, sem abrir o dialog inteiro de "Alterar configuração".
// Usa o mesmo fluxo de salvar+aplicar (onChange chama saveAndApply) - a
// escolha do usuário aqui já é a confirmação, igual ao botão "Salvar e
// aplicar" do dialog completo.
export function HotspotInterfaceQuickSwitch({
  icon: Icon,
  label,
  value,
  displayValue,
  options,
  onChange,
  disabled,
}: HotspotInterfaceQuickSwitchProps) {
  const [open, setOpen] = useState(false);
  const containerRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const handleClickOutside = (event: MouseEvent) => {
      if (containerRef.current && !containerRef.current.contains(event.target as Node)) {
        setOpen(false);
      }
    };
    document.addEventListener("mousedown", handleClickOutside);
    return () => document.removeEventListener("mousedown", handleClickOutside);
  }, [open]);

  const selectedLabel = displayValue ?? options.find((option) => option.value === value)?.label ?? value;

  return (
    <div ref={containerRef} className="relative flex min-w-0">
      <button
        type="button"
        onClick={() => setOpen((v) => !v)}
        disabled={disabled}
        className="flex h-full w-full appearance-none items-center min-w-0 gap-2 rounded-lg border bg-transparent px-2.5 py-2 text-left font-sans text-foreground transition-colors hover:border-foreground/25 hover:bg-muted/50 disabled:cursor-not-allowed disabled:opacity-60"
      >
        <div className="flex h-7 w-7 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground">
          <Icon className="h-3.5 w-3.5" />
        </div>
        <div className="min-w-0 flex-1">
          <p className="truncate text-xs leading-tight text-muted-foreground">{label}</p>
          <p className="mt-0.5 line-clamp-2 break-words text-sm font-medium leading-tight" title={selectedLabel}>{selectedLabel || "—"}</p>
        </div>
        <ChevronDown className="h-3.5 w-3.5 shrink-0 text-muted-foreground/60" />
      </button>
      {open && (
        <div className="absolute left-0 top-full z-10 mt-1.5 w-60 max-w-[calc(100vw-3rem)] origin-top-left overflow-hidden rounded-lg border bg-popover shadow-elevated animate-in fade-in-0 zoom-in-95 duration-100">
          <p className="border-b border-border/60 px-2.5 py-1.5 text-[0.6875rem] font-medium text-muted-foreground">
            {label}
          </p>
          <div className="max-h-64 overflow-auto p-1">
            {options.map((option) => (
              <button
                key={option.value}
                type="button"
                onClick={() => {
                  setOpen(false);
                  if (option.value !== value) onChange(option.value);
                }}
                className={cn(
                  "flex w-full appearance-none items-center gap-2 rounded-md min-h-10 px-2 py-1.5 text-left text-sm text-foreground transition-colors hover:bg-muted",
                  option.value === value && "bg-muted font-medium",
                )}
              >
                <Check
                  className={cn("h-3.5 w-3.5 shrink-0 text-primary", option.value !== value && "invisible")}
                />
                <span className="truncate">{option.label}</span>
              </button>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
