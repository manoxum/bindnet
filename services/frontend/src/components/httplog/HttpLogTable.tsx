import { Fragment, useState } from "react";
import { Badge } from "@/components/ui/badge";
import { formatBytes } from "@/lib/format-bytes";
import type { HttpRequest } from "@/components/httplog/useHttpLog";

function statusVariant(status: number) {
  if (status >= 500) return "destructive" as const;
  if (status >= 400) return "secondary" as const;
  if (status >= 300) return "outline" as const;
  return "success" as const;
}

const time = (value: string) => new Date(value).toLocaleTimeString("pt-PT");

// Lista dos pedidos, mais recentes primeiro; clicar numa linha mostra os
// detalhes (upstream, tempos, referer, user-agent).
export function HttpLogTable({ rows }: { rows: HttpRequest[] }) {
  const [open, setOpen] = useState<number | null>(null);
  if (rows.length === 0) {
    return <p className="py-10 text-center text-sm text-muted-foreground">À espera de pedidos…</p>;
  }
  return (
    <div className="-mx-3 overflow-x-auto">
      <table className="w-full text-left text-sm">
        <thead className="border-b text-xs text-muted-foreground">
          <tr>
            <th className="hidden px-3 py-2 font-medium sm:table-cell">Hora</th>
            <th className="px-3 py-2 font-medium">Estado</th>
            <th className="px-3 py-2 font-medium">Pedido</th>
            <th className="hidden px-3 py-2 text-right font-medium sm:table-cell">Tempo</th>
            <th className="hidden px-3 py-2 text-right font-medium md:table-cell">Tamanho</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((row, index) => (
            <Fragment key={`${row.time}-${index}`}>
              <tr className="cursor-pointer border-t hover:bg-muted/50" onClick={() => setOpen(open === index ? null : index)}>
                <td className="hidden whitespace-nowrap px-3 py-2.5 align-top font-mono text-xs sm:table-cell">{time(row.time)}</td>
                <td className="px-3 py-2 align-top">
                  <Badge variant={statusVariant(row.status)}>{row.status}</Badge>
                </td>
                <td className="w-full px-3 py-2.5">
                  <span className="mr-2 font-mono text-xs text-muted-foreground sm:hidden">{time(row.time)}</span>
                  <span className="mr-2 font-mono text-xs font-semibold">{row.method}</span>
                  <span className="break-all font-mono text-xs">
                    <span className="text-muted-foreground">{row.host}</span>
                    {row.uri}
                  </span>
                </td>
                <td className="hidden whitespace-nowrap px-3 py-2.5 text-right align-top tabular-nums sm:table-cell">{row.durationMs.toFixed(0)} ms</td>
                <td className="hidden whitespace-nowrap px-3 py-2.5 text-right align-top tabular-nums md:table-cell">{formatBytes(row.bytes)}</td>
              </tr>
              {open === index && (
                <tr className="bg-muted/30">
                  <td colSpan={5} className="space-y-1 px-3 py-2 font-mono text-xs">
                    <p>Cliente: {row.client} · {row.scheme.toUpperCase()}</p>
                    <p>Upstream: {row.upstream || "— (respondido pelo nginx)"} {row.upstream && `· ${row.upstreamMs.toFixed(0)} ms`}</p>
                    {row.referer && <p className="break-all">Referer: {row.referer}</p>}
                    <p className="break-all">User-Agent: {row.userAgent || "—"}</p>
                  </td>
                </tr>
              )}
            </Fragment>
          ))}
        </tbody>
      </table>
    </div>
  );
}
