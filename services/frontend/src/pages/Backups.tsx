import { BackupExportCard } from "@/components/backup/BackupExportCard";
import { BackupRestoreCard } from "@/components/backup/BackupRestoreCard";
import { BackupScheduleCard } from "@/components/backup/BackupScheduleCard";
import { useBackup } from "@/components/backup/useBackup";
import { usePageHeader } from "@/hooks/usePageHeader";

export function BackupsPage() {
  usePageHeader({
    title: "Cópias de segurança",
    description: "Exporte, agende e restaure toda a configuração do Bindnet, sempre cifrada.",
  });
  const { config } = useBackup();
  if (!config.data) return null;
  return (
    <div className="space-y-6">
      <BackupScheduleCard config={config.data} />
      <BackupExportCard passphraseSet={config.data.passphraseSet} />
      <BackupRestoreCard />
    </div>
  );
}
