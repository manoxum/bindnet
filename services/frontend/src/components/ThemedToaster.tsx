import { Toaster } from "sonner";
import { useTheme } from "@/hooks/useTheme";

// Avisos do painel: seguem o tema escuro/claro e as cores do design system
// (por omissão o sonner segue só o tema do sistema operativo).
export function ThemedToaster() {
  const { theme } = useTheme();
  return (
    <Toaster
      theme={theme}
      richColors
      closeButton
      position="top-right"
      toastOptions={{
        classNames: {
          toast: "!rounded-xl !border-border !bg-popover !text-popover-foreground !shadow-lg",
          description: "!text-muted-foreground",
          actionButton: "!bg-primary !text-primary-foreground",
        },
      }}
    />
  );
}
