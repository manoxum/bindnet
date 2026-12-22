import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Download, Radio, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button, buttonVariants } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api, ApiError } from "@/lib/api";
import { formatBytes } from "@/components/diagnostics/format-bytes";

interface Capture {
  id: string;
  label: string;
  ip: string;
  seconds: number;
  startedAt: string;
  status: "running" | "done" | "failed";
  error?: string;
  sizeBytes: number;
}

const STATUS_LABEL = { running: "A gravar…", done: "Pronta", failed: "Falhou" } as const;

export function CaptureCard({ ip, label }: { ip?: string; label?: string }) {
  const queryClient = useQueryClient();
  const [seconds, setSeconds] = useState(30);
  const captures = useQuery<Capture[]>({
    queryKey: ["diagnostics", "captures"],
    queryFn: () => api.get<Capture[]>("/diagnostics/captures"),
    refetchInterval: (query) => (query.state.data?.some((c) => c.status === "running") ? 2000 : 15_000),
  });
  const invalidate = () => queryClient.invalidateQueries({ queryKey: ["diagnostics", "captures"] });
  const start = useMutation({
    mutationFn: () => api.post("/diagnostics/captures", { ip: ip ?? "", label: label ?? "Hotspot inteiro", seconds }),
    onSuccess: () => {
      toast.success("Captura iniciada.");
      invalidate();
    },
    onError: (error) => toast.error(error instanceof ApiError ? error.message : "Falha ao iniciar a captura"),
  });
  const remove = useMutation({ mutationFn: (id: string) => api.del(`/diagnostics/captures/${id}`), onSuccess: invalidate });
  const running = captures.data?.some((c) => c.status === "running");

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <Radio className="h-5 w-5 text-primary" />
          Capturar pacotes
        </CardTitle>
        <CardDescription>
          Grava o tráfego {ip ? `do dispositivo ${ip}` : "de todo o hotspot"} num ficheiro .pcap para abrir no
          Wireshark. Máximo 120 s e 100 000 pacotes; as capturas ficam no worker até serem apagadas ou o worker ser
          recriado.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="flex flex-col gap-2 sm:flex-row sm:items-end">
          <div className="space-y-2">
            <Label htmlFor="capture-seconds">Duração (s)</Label>
            <Input id="capture-seconds" type="number" min={5} max={120} value={seconds} className="sm:w-28" onChange={(e) => setSeconds(Math.min(120, Math.max(5, Number(e.target.value) || 30)))} />
          </div>
          <Button disabled={start.isPending || running} onClick={() => start.mutate()}>
            Gravar {seconds} s
          </Button>
        </div>
        <div className="space-y-2">
          {(captures.data ?? []).map((capture) => (
            <div key={capture.id} className="flex flex-col gap-2 rounded-md border p-3 text-sm sm:flex-row sm:items-center sm:justify-between">
              <div className="min-w-0">
                <p className="flex flex-wrap items-center gap-2 font-medium">
                  {capture.label || capture.ip || "Hotspot inteiro"}
                  <Badge variant={capture.status === "failed" ? "destructive" : capture.status === "done" ? "success" : "outline"}>
                    {STATUS_LABEL[capture.status]}
                  </Badge>
                </p>
                <p className="text-xs text-muted-foreground">
                  {new Date(capture.startedAt).toLocaleString("pt-PT")} · {capture.seconds} s · {formatBytes(capture.sizeBytes)}
                  {capture.error ? ` · ${capture.error}` : ""}
                </p>
              </div>
              <div className="flex gap-1">
                {capture.status === "done" && (
                  <a href={`/api/diagnostics/captures/${capture.id}/file`} className={buttonVariants({ size: "sm", variant: "outline" })}>
                    <Download className="h-4 w-4" />
                    <span className="hidden sm:inline">.pcap</span>
                  </a>
                )}
                <Button size="sm" variant="ghost" aria-label="Apagar captura" disabled={capture.status === "running"} onClick={() => remove.mutate(capture.id)}>
                  <Trash2 className="h-4 w-4" />
                </Button>
              </div>
            </div>
          ))}
        </div>
      </CardContent>
    </Card>
  );
}
