import { Badge } from "@/components/ui/badge";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { KIND_LABELS, VIEW_LABELS, type QueryEntry } from "@/components/dnslog/dnslog-types";

const KIND_VARIANT = {
  blocked: "destructive",
  nxdomain: "outline",
  public: "secondary",
  mesh: "default",
  local: "success",
} as const;

interface QueryLogTableProps {
  rows: QueryEntry[];
  onClientClick: (ip: string) => void;
}

export function QueryLogTable({ rows, onClientClick }: QueryLogTableProps) {
  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead className="hidden w-24 sm:table-cell">Hora</TableHead>
          <TableHead>Domínio</TableHead>
          <TableHead className="hidden sm:table-cell">Cliente</TableHead>
          <TableHead className="hidden xl:table-cell">Tipo</TableHead>
          <TableHead>Decisão</TableHead>
          <TableHead className="hidden xl:table-cell text-right">ms</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {rows.map((row) => (
          <TableRow key={row.id}>
            <TableCell className="hidden font-mono text-xs sm:table-cell">{new Date(row.at).toLocaleTimeString("pt-PT")}</TableCell>
            <TableCell className="max-w-[8.5rem] min-[360px]:max-w-[11rem] truncate font-mono text-xs sm:max-w-[16rem] xl:max-w-md" title={row.name}>
              {row.name}
              <span className="block whitespace-normal text-muted-foreground sm:hidden">{new Date(row.at).toLocaleTimeString("pt-PT")} · {row.clientIp}</span>
            </TableCell>
            <TableCell className="hidden sm:table-cell">
              <button type="button" className="-my-1 py-1 font-mono text-xs hover:underline" onClick={() => onClientClick(row.clientIp)}>
                {row.clientIp}
              </button>
              <span className="block text-xs text-muted-foreground">{VIEW_LABELS[row.view] ?? row.view}</span>
            </TableCell>
            <TableCell className="hidden xl:table-cell text-xs">{row.qtype}</TableCell>
            <TableCell>
              <Badge variant={KIND_VARIANT[row.kind] ?? "outline"}>{KIND_LABELS[row.kind] ?? row.kind}</Badge>
            </TableCell>
            <TableCell className="hidden xl:table-cell text-right text-xs">{row.durationMs}</TableCell>
          </TableRow>
        ))}
        {rows.length === 0 && (
          <TableRow>
            <TableCell colSpan={6} className="py-8 text-center text-muted-foreground">
              Sem consultas ainda. Ligue o registo acima e espere alguns segundos.
            </TableCell>
          </TableRow>
        )}
      </TableBody>
    </Table>
  );
}
