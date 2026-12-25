import { ArrowDownToLine, CheckCircle2, Folder, FileIcon, Share2, Trash2, XCircle } from "lucide-react";
import { Button } from "@/components/ui/button";
import { formatBytes } from "@/lib/format-bytes";
import { useFileHistory, type HistoryRow } from "@/components/files/useRelayShares";

const STATUS = {
  shared: { icon: Share2, label: "Partilhado", tone: "text-muted-foreground" },
  completed: { icon: CheckCircle2, label: "Concluído", tone: "text-primary" },
  failed: { icon: XCircle, label: "Interrompido", tone: "text-destructive" },
} as const;

function describe(row: HistoryRow) {
  const size = row.kind === "folder" ? `${row.items} ficheiro(s) · ${formatBytes(row.sizeBytes)}` : formatBytes(row.sizeBytes);
  if (row.direction === "received") return `${size} · de ${row.remote || "?"}${row.origin ? ` · caixa «${row.origin}»` : ""}`;
  if (row.status === "shared") return `${size} · partilha criada`;
  const done = row.status === "failed" ? ` · ${formatBytes(row.bytes)} enviados` : "";
  return `${size} · para ${row.remote || "?"}${done}`;
}

// Histórico permanente de uma secção (enviados ou recebidos).
export function FileHistoryList({ direction }: { direction: "sent" | "received" }) {
  const { history, clear } = useFileHistory(direction);
  const rows = history.data ?? [];
  if (rows.length === 0) return <p className="rounded-lg border border-dashed px-4 py-10 text-center text-sm text-muted-foreground">Ainda não há histórico.</p>;
  return (
    <div className="space-y-2">
      <ul className="divide-y rounded-lg border bg-card">
        {rows.map((row) => {
          const status = STATUS[row.status];
          const Icon = row.direction === "received" ? ArrowDownToLine : row.kind === "folder" ? Folder : FileIcon;
          return (
            <li key={row.id} className="flex items-center gap-3 px-3 py-2.5">
              <Icon className="h-4 w-4 shrink-0 text-muted-foreground" />
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-medium">{row.name}</p>
                <p className="truncate text-xs text-muted-foreground">{describe(row)}</p>
              </div>
              <div className="shrink-0 text-right">
                <p className={`flex items-center justify-end gap-1 text-xs ${status.tone}`}>
                  <status.icon className="h-3.5 w-3.5" />
                  {status.label}
                </p>
                <p className="text-xs text-muted-foreground">{new Date(row.createdAt).toLocaleString("pt-PT", { dateStyle: "short", timeStyle: "short" })}</p>
              </div>
            </li>
          );
        })}
      </ul>
      <div className="flex justify-end">
        <Button size="sm" variant="ghost" disabled={clear.isPending} onClick={() => clear.mutate()}>
          <Trash2 className="h-4 w-4" />
          Limpar histórico
        </Button>
      </div>
    </div>
  );
}
