import { cn } from "@/lib/utils";

interface SwitchProps {
  id?: string;
  checked: boolean;
  disabled?: boolean;
  onCheckedChange: (checked: boolean) => void;
  "aria-label"?: string;
  className?: string;
}

// Interruptor liga/desliga. Implementado como <button role="switch">
// em vez de @radix-ui/react-switch de propósito: esse pacote não está
// nas dependências (ver package.json, que só traz dialog/label/tabs do
// Radix) e um interruptor não justifica adicionar um — role +
// aria-checked + foco por teclado entregam a mesma semântica de
// acessibilidade que o Radix daria aqui.
//
// type="button" é obrigatório: o componente é usado dentro de <form>
// (HotspotServiceTab), e o padrão do HTML submeteria o formulário a
// cada clique.
export function Switch({ id, checked, disabled, onCheckedChange, className, ...props }: SwitchProps) {
  return (
    <button
      id={id}
      type="button"
      role="switch"
      aria-checked={checked}
      disabled={disabled}
      onClick={() => onCheckedChange(!checked)}
      className={cn(
        // a área de toque passa do desenho (24 px) para cerca de 40 px
        "relative after:absolute after:-inset-2 after:content-[''] inline-flex h-6 w-11 shrink-0 cursor-pointer items-center rounded-full border-2 border-transparent transition-colors",
        "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background",
        "disabled:cursor-not-allowed disabled:opacity-50",
        checked ? "bg-primary" : "bg-input",
        className,
      )}
      {...props}
    >
      <span
        className={cn(
          "pointer-events-none block h-5 w-5 rounded-full bg-background shadow-md ring-0 transition-transform duration-200",
          checked ? "translate-x-5" : "translate-x-0",
        )}
      />
    </button>
  );
}
