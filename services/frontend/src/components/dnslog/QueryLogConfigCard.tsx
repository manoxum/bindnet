import { Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { useQueryLogAdmin } from "@/components/dnslog/useQueryLog";

const RETENTION_OPTIONS = [1, 6, 24, 72, 168];

export function QueryLogConfigCard() {
  const { config, stats, saveConfig, clear } = useQueryLogAdmin();
  const current = config.data;

  return (
    <Card>
      <CardContent className="flex flex-col gap-4 pt-6 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex items-center gap-3">
          <Switch
            id="query-log-enabled"
            checked={current?.enabled ?? false}
            disabled={!current || saveConfig.isPending}
            onCheckedChange={(enabled) => current && saveConfig.mutate({ ...current, enabled })}
          />
          <div>
            <Label htmlFor="query-log-enabled">Registar consultas DNS</Label>
            <p className="text-xs text-muted-foreground">
              Guarda nome, cliente e decisão de cada consulta. Desligado por omissão (dados de navegação).
            </p>
          </div>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Label htmlFor="query-log-retention" className="text-sm">
            Guardar
          </Label>
          <select
            id="query-log-retention"
            className="h-9 rounded-md border bg-background px-2 text-sm"
            value={current?.retentionHours ?? 24}
            disabled={!current}
            onChange={(e) => current && saveConfig.mutate({ ...current, retentionHours: Number(e.target.value) })}
          >
            {RETENTION_OPTIONS.map((hours) => (
              <option key={hours} value={hours}>
                {hours < 24 ? `${hours} h` : `${hours / 24} dia(s)`}
              </option>
            ))}
          </select>
          <Button size="sm" variant="outline" onClick={() => clear.mutate()} disabled={clear.isPending}>
            <Trash2 className="h-4 w-4" />
            Apagar registo
          </Button>
        </div>
      </CardContent>
      {stats.data && (
        <CardContent className="grid grid-cols-2 gap-3 border-t pt-4 text-sm sm:grid-cols-4">
          <Stat label="Consultas (1 h)" value={stats.data.total} />
          <Stat label="Bloqueadas (1 h)" value={stats.data.blocked} />
          <Stat label="Domínio mais pedido" text={stats.data.topDomains[0]?.key ?? "—"} />
          <Stat label="Cliente mais ativo" text={stats.data.topClients[0]?.key ?? "—"} />
        </CardContent>
      )}
    </Card>
  );
}

function Stat({ label, value, text }: { label: string; value?: number; text?: string }) {
  return (
    <div className="min-w-0 rounded-md border p-3">
      <p className="text-xs text-muted-foreground">{label}</p>
      <p className="truncate font-semibold">{value !== undefined ? value.toLocaleString("pt-PT") : text}</p>
    </div>
  );
}
