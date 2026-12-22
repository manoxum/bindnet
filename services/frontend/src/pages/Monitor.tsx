import { MonitorTargetsCard } from "@/components/monitor/MonitorTargetsCard";
import { NotificationsCard } from "@/components/monitor/NotificationsCard";
import { usePageHeader } from "@/hooks/usePageHeader";

export function MonitorPage() {
  usePageHeader({
    title: "Monitor",
    description: "Disponibilidade de sites e serviços, e para onde enviar os avisos do Bindnet.",
  });
  return (
    <div className="space-y-6">
      <MonitorTargetsCard />
      <NotificationsCard />
    </div>
  );
}
