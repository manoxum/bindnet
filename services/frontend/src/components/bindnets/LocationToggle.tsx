import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { Radar } from "lucide-react";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { api, ApiError } from "@/lib/api";

const configKey = ["dns", "config"];

// Localização: com ela ligada, a busca de outros Bindnets na rede encontra este
// servidor e o emparelhamento anuncia os seus endereços. Desligada, ele não
// aparece na busca e só emparelha se alguém indicar o endereço à mão. Vale na
// hora, sem reiniciar nada (padrão: ligada).
export function LocationToggle() {
  const queryClient = useQueryClient();
  const config = useQuery<Record<string, string>>({
    queryKey: configKey,
    queryFn: () => api.get<Record<string, string>>("/dns/config"),
  });
  const visible = config.data?.DISCOVER_VISIBLE !== "false";

  const save = useMutation({
    mutationFn: (next: boolean) => api.patch("/dns/config", { DISCOVER_VISIBLE: String(next) }),
    onSuccess: (_, next) => {
      toast.success(next ? "Localização ativada: outros Bindnets já te encontram na busca." : "Localização desativada: só emparelham pelo teu endereço, à mão.");
      queryClient.invalidateQueries({ queryKey: configKey });
    },
    onError: (error) => toast.error(error instanceof ApiError ? error.message : "Falha ao alterar a localização"),
  });

  return (
    <div className="flex items-start justify-between gap-4 rounded-lg border bg-card p-4">
      <div className="flex items-start gap-3">
        <Radar className="mt-0.5 h-4 w-4 text-muted-foreground" />
        <div className="space-y-1">
          <Label htmlFor="location-toggle">Permitir que outros Bindnets me localizem</Label>
          <p className="text-xs text-muted-foreground">
            {visible
              ? "Aparece na busca dos outros Bindnets e anuncia os seus endereços no emparelhamento."
              : "Não aparece na busca nem anuncia endereços: o emparelhamento só funciona se o outro Bindnet usar o teu endereço à mão."}
          </p>
        </div>
      </div>
      <Switch
        id="location-toggle"
        checked={visible}
        disabled={config.isLoading || save.isPending}
        onCheckedChange={(next) => save.mutate(next)}
      />
    </div>
  );
}
