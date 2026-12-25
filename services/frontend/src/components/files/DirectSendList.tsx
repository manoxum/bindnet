import { AlertCircle, Check, Loader2, RefreshCw } from "lucide-react";
import { Button } from "@/components/ui/button";
import { peerLabel } from "@/components/files/usePeerFiles";
import type { DirectJob } from "@/components/files/useDirectSend";
import { formatBytes } from "@/lib/format-bytes";

function status(job: DirectJob) {
  if (job.state === "queued") return "Na fila";
  if (job.state === "failed") return job.error;
  if (job.state === "done") return job.peer.mobile ? "Entregue: já aparece no app" : "Entregue: falta aceitar do outro lado";
  return job.progress < 1 ? `A enviar ${Math.round(job.progress * 100)}%` : "A entregar…";
}

// Envios diretos desta sessão, com o progresso de cada ficheiro.
export function DirectSendList({ jobs, onRetry, onClear }: { jobs: DirectJob[]; onRetry: (job: DirectJob) => void; onClear: () => void }) {
  if (jobs.length === 0) return null;
  return (
    <section className="space-y-2" aria-live="polite">
      <div className="flex items-center justify-between gap-2">
        <h3 className="text-sm font-medium">Envios diretos</h3>
        {jobs.some((job) => job.state === "done" || job.state === "failed") && (
          <Button size="sm" variant="ghost" onClick={onClear}>
            Limpar concluídos
          </Button>
        )}
      </div>
      {jobs.map((job) => (
        <div key={job.id} className="relative overflow-hidden rounded-lg border bg-card p-3">
          <div className="flex items-center gap-3">
            <span className="shrink-0 text-muted-foreground">
              {job.state === "done" ? <Check className="h-4 w-4 text-primary" /> : job.state === "failed" ? <AlertCircle className="h-4 w-4 text-destructive" /> : <Loader2 className="h-4 w-4 animate-spin" />}
            </span>
            <div className="min-w-0 flex-1">
              <p className="truncate text-sm font-medium" title={job.name}>
                {job.name}
              </p>
              <p className={job.state === "failed" ? "text-xs text-destructive [overflow-wrap:anywhere]" : "truncate text-xs text-muted-foreground"}>
                {peerLabel(job.peer)} · {formatBytes(job.size)} · {status(job)}
              </p>
            </div>
            {job.state === "failed" && (
              <Button size="sm" variant="outline" onClick={() => onRetry(job)}>
                <RefreshCw className="h-4 w-4" />
                Repetir
              </Button>
            )}
          </div>
          {job.state === "sending" && <div className="absolute inset-x-0 bottom-0 h-0.5 origin-left bg-primary transition-transform duration-200" style={{ transform: `scaleX(${job.progress})` }} />}
        </div>
      ))}
    </section>
  );
}
