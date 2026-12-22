import { useState } from "react";
import { Link } from "react-router-dom";
import { Search } from "lucide-react";
import { Input } from "@/components/ui/input";
import { FeatureCard, toneFor } from "@/components/home/FeatureCard";
import { navGroups } from "@/components/layout/nav-items";
import { useAreas, useVisibleNavGroups } from "@/hooks/useAreas";
import { usePageHeader } from "@/hooks/usePageHeader";
import { allAreaIds } from "@/lib/areas";

// Cor estável por grupo (índice em navGroups, não no filtrado pelas áreas):
// sem secções, é a cor que indica a área de cada tile.
const toneByPath = new Map(
  navGroups.flatMap((group, index) => group.items.map((item) => [item.to, toneFor(index)] as const)),
);

const normalize = (text: string) => text.normalize("NFD").replace(/\p{Diacritic}/gu, "").toLowerCase();

// Página inicial do painel: launcher com todas as funcionalidades das áreas
// ativas numa só grelha contínua a ocupar a largura toda, mais a pesquisa.
export function HomePage() {
  usePageHeader({ title: "Início" });
  const groups = useVisibleNavGroups();
  const { active } = useAreas();
  const [query, setQuery] = useState("");

  const term = normalize(query.trim());
  const items = groups.flatMap((group) =>
    group.items
      .filter((item) => !term || normalize(`${item.label} ${item.description} ${group.label}`).includes(term))
      .map((item) => ({ item, group: group.label })),
  );

  return (
    <div className="space-y-8 px-1 py-2 sm:px-6 sm:py-4 lg:px-12 lg:py-6">
      <div className="relative">
        <Search className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          autoFocus
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Procurar uma funcionalidade (ex.: vouchers, certificados, cópias)…"
          aria-label="Procurar funcionalidade"
          className="h-12 pl-10 text-base"
        />
      </div>

      <div className="grid grid-cols-[repeat(auto-fill,minmax(7.5rem,1fr))] gap-3 sm:grid-cols-[repeat(auto-fill,minmax(10.5rem,1fr))] sm:gap-4">
        {items.map(({ item, group }) => (
          <FeatureCard key={item.to} item={item} group={group} tone={toneByPath.get(item.to)!} />
        ))}
      </div>

      {items.length === 0 && (
        <p className="py-10 text-center text-sm text-muted-foreground">Nenhuma funcionalidade corresponde a «{query}».</p>
      )}

      {active.length < allAreaIds.length && (
        <p className="text-center text-sm text-muted-foreground">
          Há áreas desativadas.{" "}
          <Link to="/settings" className="font-medium text-primary underline-offset-4 hover:underline">
            Ativar mais funcionalidades nas Configurações
          </Link>
        </p>
      )}
    </div>
  );
}
