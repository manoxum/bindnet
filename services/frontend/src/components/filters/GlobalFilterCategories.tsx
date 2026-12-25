import { Check } from "lucide-react";
import { cn } from "@/lib/utils";
import type { ContentCategory } from "@/components/hotspot/hotspot-content-types";

interface GlobalFilterCategoriesProps {
  categories: ContentCategory[];
  selected: string[];
  onChange: (next: string[]) => void;
}

// Categorias de listas públicas (as mesmas dos planos de conteúdo do
// hotspot), sincronizadas pelo backend uma vez por dia.
export function GlobalFilterCategories({ categories, selected, onChange }: GlobalFilterCategoriesProps) {
  const toggle = (slug: string) =>
    onChange(selected.includes(slug) ? selected.filter((item) => item !== slug) : [...selected, slug]);

  return (
    <div className="space-y-2">
      <p className="text-sm font-medium">Listas a bloquear</p>
      <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
        {categories.map((category) => {
          const active = selected.includes(category.slug);
          return (
            <button
              key={category.slug}
              type="button"
              aria-pressed={active}
              onClick={() => toggle(category.slug)}
              className={cn(
                "flex items-center gap-2 min-h-11 rounded-lg border px-3 py-2 text-left text-sm transition-colors hover:bg-muted/50",
                active && "border-primary/50 bg-primary/5",
              )}
            >
              <span
                className={cn(
                  "flex h-4 w-4 shrink-0 items-center justify-center rounded border",
                  active && "border-primary bg-primary text-primary-foreground",
                )}
              >
                {active && <Check className="h-3 w-3" />}
              </span>
              <span className="min-w-0 flex-1 truncate">{category.name}</span>
              <span className="text-xs text-muted-foreground">
                {category.domainCount > 0 ? category.domainCount.toLocaleString("pt-PT") : "—"}
              </span>
            </button>
          );
        })}
      </div>
    </div>
  );
}
