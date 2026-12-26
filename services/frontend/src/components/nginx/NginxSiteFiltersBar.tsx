import { Search, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { SelectNative } from "@/components/ui/select-native";
import { managedLabel, type NginxSiteFilters, type NginxSiteState } from "@/lib/nginx";

const ALL = "all";

interface NginxSiteFiltersBarProps {
  filters: NginxSiteFilters;
  /** Valores de managedBy presentes na lista. */
  origins: string[];
  shown: number;
  total: number;
  active: boolean;
  onChange: (next: Partial<NginxSiteFilters>) => void;
  onClear: () => void;
}

export function NginxSiteFiltersBar({ filters, origins, shown, total, active, onChange, onClear }: NginxSiteFiltersBarProps) {
  // Mantém a origem escolhida na lista mesmo que já nenhum site a tenha.
  const options = filters.origin === null || origins.includes(filters.origin) ? origins : [...origins, filters.origin];
  const originValue = (origin: string) => `by:${origin}`;

  return (
    <div className="space-y-2">
      <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-[minmax(0,1fr)_11rem_13rem]">
        <div className="relative sm:col-span-2 lg:col-span-1">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            type="search"
            value={filters.query}
            onChange={(event) => onChange({ query: event.target.value })}
            placeholder="Pesquisar por nome ou domínio"
            aria-label="Pesquisar sites"
            className="pl-9"
          />
        </div>
        <SelectNative
          value={filters.state}
          onChange={(event) => onChange({ state: event.target.value as NginxSiteState })}
          aria-label="Filtrar por estado"
        >
          <option value="all">Todos os estados</option>
          <option value="enabled">Ativos</option>
          <option value="disabled">Desativados</option>
        </SelectNative>
        <SelectNative
          value={filters.origin === null ? ALL : originValue(filters.origin)}
          onChange={(event) => onChange({ origin: event.target.value === ALL ? null : event.target.value.slice(3) })}
          aria-label="Filtrar por origem"
        >
          <option value={ALL}>Todas as origens</option>
          {options.map((origin) => (
            <option key={origin} value={originValue(origin)}>
              {managedLabel(origin)}
            </option>
          ))}
        </SelectNative>
      </div>
      <div className="flex min-h-9 flex-wrap items-center justify-between gap-2">
        <p className="text-sm text-muted-foreground" aria-live="polite">
          {active ? `${shown} de ${total} sites` : `${total} ${total === 1 ? "site" : "sites"}`}
        </p>
        {active && (
          <Button variant="ghost" size="sm" onClick={onClear}>
            <X className="h-4 w-4" /> Limpar filtros
          </Button>
        )}
      </div>
    </div>
  );
}
