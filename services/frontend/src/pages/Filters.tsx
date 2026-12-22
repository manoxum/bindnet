import { GlobalFilterCard } from "@/components/filters/GlobalFilterCard";
import { ParentalSchedulesCard } from "@/components/filters/ParentalSchedulesCard";
import { usePageHeader } from "@/hooks/usePageHeader";

export function FiltersPage() {
  usePageHeader({
    title: "Filtros",
    description: "Bloqueio de anúncios e rastreadores para toda a rede e controlo parental por horário.",
  });

  return (
    <div className="space-y-6">
      <GlobalFilterCard />
      <ParentalSchedulesCard />
    </div>
  );
}
