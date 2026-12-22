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
  const sections = groups
    .map((group) => ({
      group,
      items: group.items.filter(
        (item) => !term || normalize(`${item.label} ${item.description} ${group.label}`).includes(term),
      ),
    }))
    .filter((section) => section.items.length > 0);

  return (
    <div className="mx-auto max-w-6xl space-y-8 py-2 sm:py-4">
      <div className="space-y-2">
        <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">O que quer fazer hoje?</h1>
        <p className="text-base text-muted-foreground">Escolha uma funcionalidade ou procure pelo nome.</p>
      </div>

      <div className="relative">
        <Search className="pointer-events-none absolute left-4 top-1/2 h-5 w-5 -translate-y-1/2 text-muted-foreground" />
        <Input
          autoFocus
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Procurar (ex.: vouchers, certificados, cópias)…"
          aria-label="Procurar funcionalidade"
          className="h-14 rounded-xl pl-12 text-base shadow-soft"
        />
      </div>

      <div className="space-y-8">
        {sections.map(({ group, items }) => (
          <section key={group.label} className="space-y-3">
            <h2 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">{group.label}</h2>
            <div className="stagger grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
              {items.map((item) => (
                <FeatureCard key={item.to} item={item} tone={toneByPath.get(item.to)!} />
              ))}
            </div>
          </section>
        ))}
      </div>

      {sections.length === 0 && (
        <p className="py-10 text-center text-base text-muted-foreground">Nenhuma funcionalidade corresponde a «{query}».</p>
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
