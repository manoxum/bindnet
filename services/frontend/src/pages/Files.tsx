import { DropBoxesCard } from "@/components/files/DropBoxesCard";
import { SharedFilesCard } from "@/components/files/SharedFilesCard";
import { usePageHeader } from "@/hooks/usePageHeader";

export function FilesPage() {
  usePageHeader({
    title: "Ficheiros",
    description: "Partilhe ficheiros na rede local por link ou QR, e receba ficheiros de telemóveis sem instalar nada.",
  });
  return (
    <div className="space-y-6">
      <SharedFilesCard />
      <DropBoxesCard />
    </div>
  );
}
