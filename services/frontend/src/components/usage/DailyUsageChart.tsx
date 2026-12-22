import { formatBytes } from "@/components/diagnostics/format-bytes";

export interface DailyTotal {
  day: string;
  downloadBytes: number;
  uploadBytes: number;
}

function dayLabel(day: string) {
  const [, month, date] = day.split("-");
  return `${date}/${month}`;
}

// Uma série (consumo total por dia): barras finas com o topo arredondado e
// tooltip por barra. Sem legenda (série única); os números exatos ficam na
// tabela por dia (recolhida por baixo do gráfico).
export function DailyUsageChart({ days }: { days: DailyTotal[] }) {
  const totals = days.map((d) => d.downloadBytes + d.uploadBytes);
  const peak = Math.max(1, ...totals);

  if (days.length === 0) {
    return <p className="py-10 text-center text-sm text-muted-foreground">Ainda sem consumo registado neste período.</p>;
  }
  return (
    <figure className="space-y-2" aria-label="Consumo total por dia">
      <div className="flex h-48 items-end gap-[2px] border-b border-border/60">
        {days.map((day, index) => (
          <div key={day.day} className="group relative flex h-full min-w-0 flex-1 items-end justify-center">
            <div
              className="w-full max-w-6 rounded-t bg-primary/80 transition-colors group-hover:bg-primary"
              style={{ height: `${Math.max(1, (totals[index] / peak) * 100)}%` }}
            />
            <div className="pointer-events-none absolute bottom-full z-10 mb-1 hidden whitespace-nowrap rounded-md border bg-popover px-2 py-1 text-xs text-popover-foreground shadow group-hover:block">
              <p className="font-medium">{dayLabel(day.day)}</p>
              <p>Total: {formatBytes(totals[index])}</p>
              <p className="text-muted-foreground">
                ↓ {formatBytes(day.downloadBytes)} · ↑ {formatBytes(day.uploadBytes)}
              </p>
            </div>
          </div>
        ))}
      </div>
      <div className="flex justify-between text-xs text-muted-foreground">
        <span>{dayLabel(days[0].day)}</span>
        <span>pico {formatBytes(peak)}</span>
        <span>{dayLabel(days[days.length - 1].day)}</span>
      </div>
      <details className="text-sm">
        <summary className="cursor-pointer text-muted-foreground">Ver tabela por dia</summary>
        <table className="mt-2 w-full text-left">
          <thead className="text-xs text-muted-foreground">
            <tr>
              <th className="py-1 font-medium">Dia</th>
              <th className="py-1 text-right font-medium">Download</th>
              <th className="py-1 text-right font-medium">Upload</th>
              <th className="py-1 text-right font-medium">Total</th>
            </tr>
          </thead>
          <tbody>
            {[...days].reverse().map((day) => (
              <tr key={day.day} className="border-t border-border/50">
                <td className="py-1">{dayLabel(day.day)}</td>
                <td className="py-1 text-right">{formatBytes(day.downloadBytes)}</td>
                <td className="py-1 text-right">{formatBytes(day.uploadBytes)}</td>
                <td className="py-1 text-right">{formatBytes(day.downloadBytes + day.uploadBytes)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </details>
    </figure>
  );
}
