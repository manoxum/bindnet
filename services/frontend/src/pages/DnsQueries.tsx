import { useState } from "react";
import { Pause, Play, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { QueryLogConfigCard } from "@/components/dnslog/QueryLogConfigCard";
import { QueryLogTable } from "@/components/dnslog/QueryLogTable";
import { KIND_LABELS, type QueryKind } from "@/components/dnslog/dnslog-types";
import { useLiveQueryLog } from "@/components/dnslog/useQueryLog";
import { usePageHeader } from "@/hooks/usePageHeader";

export function DnsQueriesPage() {
  usePageHeader({
    title: "Consultas DNS",
    description: "O que cada cliente está a resolver, em tempo real, e que decisão o DNS tomou.",
  });
  const [search, setSearch] = useState("");
  const [kind, setKind] = useState("");
  const [client, setClient] = useState("");
  const [paused, setPaused] = useState(false);
  const rows = useLiveQueryLog({ q: search.trim(), kind, client }, paused);

  return (
    <div className="space-y-4">
      <QueryLogConfigCard />
      <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
        <Input placeholder="Filtrar domínio" value={search} onChange={(e) => setSearch(e.target.value)} className="sm:w-64" />
        <select
          aria-label="Filtrar decisão"
          className="h-10 rounded-md border bg-background px-2 text-sm"
          value={kind}
          onChange={(e) => setKind(e.target.value)}
        >
          <option value="">Todas as decisões</option>
          {(Object.keys(KIND_LABELS) as QueryKind[]).map((key) => (
            <option key={key} value={key}>
              {KIND_LABELS[key]}
            </option>
          ))}
        </select>
        {client && (
          <Button variant="outline" size="sm" onClick={() => setClient("")}>
            Cliente {client}
            <X className="h-4 w-4" />
          </Button>
        )}
        <Button variant="outline" size="sm" className="sm:ml-auto" onClick={() => setPaused((p) => !p)}>
          {paused ? <Play className="h-4 w-4" /> : <Pause className="h-4 w-4" />}
          {paused ? "Retomar" : "Pausar"}
        </Button>
      </div>
      <Card>
        <CardContent className="p-0">
          <QueryLogTable rows={rows} onClientClick={setClient} />
        </CardContent>
      </Card>
    </div>
  );
}
