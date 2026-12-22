import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Gauge } from "lucide-react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { api, ApiError } from "@/lib/api";
import { ImpairmentFields } from "@/components/diagnostics/ImpairmentFields";
import { IMPAIRMENT_PRESETS, type Impairment } from "@/components/diagnostics/impairment-presets";

export function ImpairmentCard({ mac }: { mac: string }) {
  const queryClient = useQueryClient();
  const key = ["hotspot", "impairment", mac];
  const current = useQuery<{ impairment: Impairment | null }>({
    queryKey: key,
    queryFn: () => api.get(`/hotspot/devices/${encodeURIComponent(mac)}/impairment`),
    refetchInterval: 30_000,
  });
  const [form, setForm] = useState<Impairment>(IMPAIRMENT_PRESETS[0].value);
  const [minutes, setMinutes] = useState(15);

  useEffect(() => {
    if (current.data?.impairment) setForm(current.data.impairment);
  }, [current.data]);

  const onError = (error: unknown) => toast.error(error instanceof ApiError ? error.message : "Falha na simulação");
  const done = (message: string) => {
    toast.success(message);
    queryClient.invalidateQueries({ queryKey: key });
  };
  const apply = useMutation({
    mutationFn: () => api.put(`/hotspot/devices/${encodeURIComponent(mac)}/impairment`, { ...form, durationMinutes: minutes }),
    onSuccess: () => done("Simulação aplicada."),
    onError,
  });
  const clear = useMutation({
    mutationFn: () => api.del(`/hotspot/devices/${encodeURIComponent(mac)}/impairment`),
    onSuccess: () => done("Rede normal reposta."),
    onError,
  });
  const active = current.data?.impairment;

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex flex-wrap items-center gap-2">
          <Gauge className="h-5 w-5 text-primary" />
          Simular rede má
          {active?.expiresAt && (
            <Badge variant="success">Ativa até {new Date(active.expiresAt).toLocaleTimeString("pt-PT")}</Badge>
          )}
        </CardTitle>
        <CardDescription>
          Acrescenta atraso, variação, perda de pacotes e limite de taxa ao tráfego que chega a este dispositivo (sentido
          servidor → dispositivo). É sempre temporário e volta ao normal sozinho.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="flex flex-wrap gap-2">
          {IMPAIRMENT_PRESETS.map((preset) => (
            <Button key={preset.id} size="sm" variant="outline" onClick={() => setForm(preset.value)}>
              {preset.label}
            </Button>
          ))}
        </div>
        <ImpairmentFields value={form} minutes={minutes} onChange={setForm} onMinutesChange={setMinutes} />
      </CardContent>
      <CardFooter className="flex flex-col gap-2 border-t pt-4 sm:flex-row sm:justify-end">
        <Button variant="outline" disabled={!active || clear.isPending} onClick={() => clear.mutate()}>
          Repor rede normal
        </Button>
        <Button disabled={apply.isPending} onClick={() => apply.mutate()}>
          Aplicar simulação
        </Button>
      </CardFooter>
    </Card>
  );
}
