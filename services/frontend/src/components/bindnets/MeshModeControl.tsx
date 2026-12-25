import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { Label } from "@/components/ui/label";
import { api, ApiError } from "@/lib/api";
import { cn } from "@/lib/utils";

const configKey = ["dns", "config"];

type MeshMode = "both" | "receive" | "send" | "off";

const modes: { value: MeshMode; label: string; hint: string }[] = [
  { value: "both", label: "Dois sentidos", hint: "Ofereces os teus serviços e usas os dos Bindnets emparelhados." },
  { value: "receive", label: "Só receber", hint: "Usas os serviços dos outros, mas não ofereces os teus." },
  { value: "send", label: "Só enviar", hint: "Ofereces os teus serviços, mas não usas os dos outros." },
  { value: "off", label: "Desligada", hint: "Nenhum serviço circula na malha. Os emparelhamentos continuam ativos." },
];

// Liga e desliga a malha deste Bindnet, por sentido. Vale em segundos, sem
// reiniciar nada; os emparelhamentos (chaves, canais, termos) não se tocam.
export function MeshModeControl() {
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
    <div className="space-y-4 p-5">
      <div className="space-y-1">
        <Label>Partilha de serviços</Label>
        <p className="min-h-10 text-sm text-muted-foreground sm:min-h-0">{modes.find((mode) => mode.value === current)?.hint}</p>
      </div>
      <div className="grid grid-cols-2 gap-1 rounded-lg bg-muted p-1 sm:grid-cols-4 lg:grid-cols-2 xl:grid-cols-4" role="radiogroup" aria-label="Sentido da malha">
        {modes.map((mode) => (
          <button
            key={mode.value}
            type="button"
            role="radio"
            aria-checked={current === mode.value}
            disabled={config.isLoading || save.isPending}
            onClick={() => current !== mode.value && save.mutate(mode.value)}
            className={cn(
              "min-h-10 whitespace-nowrap rounded-md px-1 py-1.5 text-sm transition-colors disabled:opacity-60",
              current === mode.value ? "bg-primary/15 font-medium text-primary" : "text-muted-foreground hover:text-foreground",
            )}
          >
            {mode.label}
          </button>
        ))}
      </div>
    </div>
  );
}
