import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import { effectiveAreas, type AreaId } from "@/lib/areas";
import { navGroups, type NavGroup } from "@/components/layout/nav-items";
import type { PanelSettings } from "@/components/settings/settings-types";

// Áreas ativas do painel (vazio no backend = todas). Partilha a query
// ["settings"] com a tela de Configurações, que a invalida ao salvar.
export function useAreas() {
  const settings = useQuery<PanelSettings>({
    queryKey: ["settings"],
    queryFn: () => api.get<PanelSettings>("/settings"),
    staleTime: 60_000,
  });
  const active: AreaId[] = effectiveAreas(settings.data?.areas);
  return { active, isLoading: settings.isLoading };
}

/** Grupos do menu visíveis para as áreas ativas. */
export function useVisibleNavGroups(): NavGroup[] {
  const { active } = useAreas();
  return navGroups.filter((group) => !group.area || active.includes(group.area));
}
