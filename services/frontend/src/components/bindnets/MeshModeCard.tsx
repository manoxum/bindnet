import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { Network } from "lucide-react";
import { Label } from "@/components/ui/label";
import { api, ApiError } from "@/lib/api";
import { cn } from "@/lib/utils";

const configKey = ["dns", "config"];

type MeshMode = "both" | "receive" | "send" | "off";

const modes: { value: MeshMode; label: string; hint: string }[] = [
  { value: "both", label: "Nos dois sentidos", hint: "Ofereces os teus serviços e usas os dos Bindnets emparelhados." },
  { value: "receive", label: "Só receber", hint: "Usas os serviços dos outros, mas não ofereces os teus." },
  { value: "send", label: "Só enviar", hint: "Ofereces os teus serviços, mas não usas os dos outros." },
  { value: "off", label: "Desligada", hint: "Nenhum serviço circula na malha. Os emparelhamentos continuam ativos." },
];

// Liga e desliga a malha deste Bindnet, por sentido. Vale em segundos, sem
// reiniciar nada; os emparelhamentos (chaves, canais, termos) não se tocam.
export function MeshModeCard() {
  const queryClient = useQueryClient();
  const config = useQuery<Record<string, string>>({
    queryKey: configKey,
    queryFn: () => api.get<Record<string, string>>("/dns/config"),
  });
  const raw = config.data?.MESH_MODE;
  const current: MeshMode = modes.some((mode) => mode.value === raw) ? (raw as MeshMode) : "both";

  const save = useMutation({
    mutationFn: (next: MeshMode) => api.patch("/dns/config", { MESH_MODE: next }),
    onSuccess: () => {
      toast.success("Malha atualizada.");
      queryClient.invalidateQueries({ queryKey: configKey });
    },
    onError: (error) => toast.error(error instanceof ApiError ? error.message : "Falha ao alterar a malha"),
  });

  return (
    <div className="space-y-3 rounded-lg border bg-card p-4">
      <div className="flex items-start gap-3">
        <Network className="mt-0.5 h-4 w-4 text-muted-foreground" />
        <div className="space-y-1">
          <Label>Malha</Label>
          <p className="text-xs text-muted-foreground">{modes.find((mode) => mode.value === current)?.hint}</p>
        </div>
      </div>
      <div className="grid grid-cols-2 gap-2 sm:grid-cols-4" role="radiogroup" aria-label="Sentido da malha">
        {modes.map((mode) => (
          <button
            key={mode.value}
            type="button"
            role="radio"
            aria-checked={current === mode.value}
            disabled={config.isLoading || save.isPending}
            onClick={() => current !== mode.value && save.mutate(mode.value)}
            className={cn(
              "rounded-md border px-3 py-2 text-sm transition-colors disabled:opacity-60",
              current === mode.value ? "border-primary bg-primary/10 font-medium" : "hover:bg-muted",
            )}
          >
            {mode.label}
          </button>
        ))}
      </div>
    </div>
  );
}
