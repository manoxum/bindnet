import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { api } from "@/lib/api";
import { formatBytes } from "@/lib/format-bytes";
import { DailyUsageChart, type DailyTotal } from "@/components/usage/DailyUsageChart";
import { usePageHeader } from "@/hooks/usePageHeader";

interface UsageSummary {
  days: DailyTotal[];
  topDevices: { mac: string; name: string; downloadBytes: number; uploadBytes: number }[];
}

const RANGES = [7, 30, 90];

// Dias sem consumo não vêm da API: preenche-os com zero para o eixo do
// tempo não saltar dias.
function fillDays(days: DailyTotal[], range: number): DailyTotal[] {
  const byDay = new Map(days.map((d) => [d.day, d]));
  const out: DailyTotal[] = [];
  for (let offset = range - 1; offset >= 0; offset -= 1) {
    const date = new Date();
    date.setDate(date.getDate() - offset);
    const key = `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, "0")}-${String(date.getDate()).padStart(2, "0")}`;
    out.push(byDay.get(key) ?? { day: key, downloadBytes: 0, uploadBytes: 0 });
  }
  return out;
}

export function StatisticsPage() {
  usePageHeader({ title: "Estatísticas", description: "Consumo de dados do hotspot por dia e por dispositivo." });
  const [range, setRange] = useState(30);
  const usage = useQuery<UsageSummary>({
    queryKey: ["hotspot", "usage", "daily", range],
    queryFn: () => api.get<UsageSummary>(`/hotspot/usage/daily?days=${range}`),
    refetchInterval: 60_000,
  });
  const days = usage.data ? fillDays(usage.data.days, range) : [];
  const total = days.reduce((sum, d) => sum + d.downloadBytes + d.uploadBytes, 0);

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <p className="text-sm text-muted-foreground">
          {formatBytes(total)} nos últimos {range} dias. Atualizado a cada minuto.
        </p>
        <div className="flex w-full gap-0.5 rounded-lg bg-muted p-1 sm:w-auto" role="group" aria-label="Período">
          {RANGES.map((value) => (
            <button
              key={value}
              type="button"
              aria-pressed={range === value}
              onClick={() => setRange(value)}
              className={`h-9 flex-1 whitespace-nowrap rounded-md px-3 text-sm font-medium transition-colors sm:flex-none ${range === value ? "bg-background text-foreground ring-1 ring-border" : "text-muted-foreground hover:text-foreground"}`}
            >
              {value} dias
            </button>
          ))}
        </div>
      </div>
      <Card>
        <CardHeader>
          <CardTitle>Consumo total por dia</CardTitle>
        </CardHeader>
        <CardContent>
          <DailyUsageChart days={days} />
        </CardContent>
      </Card>
      <Card>
        <CardHeader>
          <CardTitle>Dispositivos que mais consumiram</CardTitle>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Dispositivo</TableHead>
                <TableHead className="hidden text-right min-[420px]:table-cell">Download</TableHead>
                <TableHead className="hidden text-right sm:table-cell">Upload</TableHead>
                <TableHead className="text-right">Total</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {(usage.data?.topDevices ?? []).map((device) => (
                <TableRow key={device.mac}>
                  <TableCell>
                    <span className="block max-w-[9rem] truncate font-medium sm:max-w-xs">{device.name || device.mac}</span>
                    <span className="block font-mono text-xs text-muted-foreground">{device.mac}</span>
                  </TableCell>
                  <TableCell className="hidden whitespace-nowrap text-right tabular-nums min-[420px]:table-cell">{formatBytes(device.downloadBytes)}</TableCell>
                  <TableCell className="hidden whitespace-nowrap text-right tabular-nums sm:table-cell">{formatBytes(device.uploadBytes)}</TableCell>
                  <TableCell className="whitespace-nowrap text-right font-medium tabular-nums">{formatBytes(device.downloadBytes + device.uploadBytes)}</TableCell>
                </TableRow>
              ))}
              {usage.data && (usage.data.topDevices ?? []).length === 0 && (
                <TableRow>
                  <TableCell colSpan={4} className="py-10 text-center text-muted-foreground">
                    Ainda sem consumo registado neste período.
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  );
}
