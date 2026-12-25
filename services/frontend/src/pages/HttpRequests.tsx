import { useMemo, useState } from "react";
import { Pause, Play, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { SelectNative } from "@/components/ui/select-native";
import { HttpLogTable } from "@/components/httplog/HttpLogTable";
import { useHttpLog } from "@/components/httplog/useHttpLog";
import { usePageHeader } from "@/hooks/usePageHeader";
import { api, ApiError } from "@/lib/api";

export function HttpRequestsPage() {
  usePageHeader({
    title: "Pedidos HTTP",
    description: "Inspetor dos pedidos que passam pelo nginx de borda: sites do Bindnet e apps publicadas pelo KaxaFirme.",
  });
  const [host, setHost] = useState("");
  const [q, setQ] = useState("");
  const [status, setStatus] = useState("");
  const [paused, setPaused] = useState(false);
  const [toggling, setToggling] = useState(false);
  const filter = useMemo(() => ({ host: host.trim(), q: q.trim(), status }), [host, q, status]);
  const { rows, enabled, error, clearRows, setEnabled } = useHttpLog(filter, paused);

  const toggle = async (next: boolean) => {
    setToggling(true);
    try {
      await api.put("/http-log/config", { enabled: next });
      setEnabled(next);
      toast.success(next ? "Registo de pedidos ligado (o nginx foi recarregado)." : "Registo de pedidos desligado e apagado.");
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : "Falha ao alterar o registo");
    } finally {
      setToggling(false);
    }
  };
  const clear = async () => {
    await api.del("/http-log");
    clearRows();
  };

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
          <div className="min-w-0 space-y-1">
            <CardTitle>Registo de pedidos</CardTitle>
            <CardDescription>
              Guarda método, endereço, estado, tempos e upstream de cada pedido (sem cabeçalhos nem corpos). Os URLs
              podem conter tokens: desligue quando não estiver a depurar. Limite de 50 MB, depois recomeça.
            </CardDescription>
          </div>
          <div className="flex shrink-0 items-center gap-2">
            <Switch id="httplog-enabled" checked={enabled === true} disabled={toggling || enabled === null} onCheckedChange={toggle} />
            <label htmlFor="httplog-enabled" className="text-sm">
              {enabled ? "Ligado" : "Desligado"}
            </label>
          </div>
        </CardHeader>
      </Card>
      <Card>
        <CardContent className="space-y-4 pt-5">
          <div className="flex flex-col gap-2 md:flex-row">
            <Input placeholder="Host (ex.: app.costa.bnet)" value={host} onChange={(e) => setHost(e.target.value)} />
            <Input placeholder="Caminho contém…" value={q} onChange={(e) => setQ(e.target.value)} />
            <SelectNative aria-label="Estado" className="md:w-52 md:shrink-0" value={status} onChange={(e) => setStatus(e.target.value)}>
              <option value="">Todos os estados</option>
              <option value="2xx">2xx</option>
              <option value="3xx">3xx</option>
              <option value="4xx">4xx</option>
              <option value="5xx">5xx</option>
              <option value="err">Só erros (≥ 400)</option>
            </SelectNative>
            <div className="flex gap-2">
              <Button variant="outline" className="flex-1 md:flex-none" aria-label={paused ? "Retomar" : "Pausar"} onClick={() => setPaused(!paused)}>
                {paused ? <Play className="h-4 w-4" /> : <Pause className="h-4 w-4" />}
              </Button>
              <Button variant="outline" className="flex-1 md:flex-none" aria-label="Limpar registo" onClick={clear}>
                <Trash2 className="h-4 w-4" />
              </Button>
            </div>
          </div>
          {error && <p className="text-sm text-destructive">{error}</p>}
          {enabled === false && rows.length === 0 ? (
            <p className="py-10 text-center text-sm text-muted-foreground">Ligue o registo para ver os pedidos.</p>
          ) : (
            <HttpLogTable rows={rows} />
          )}
        </CardContent>
      </Card>
    </div>
  );
}
