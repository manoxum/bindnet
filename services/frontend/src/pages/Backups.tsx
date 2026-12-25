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
  if (config.isError) {
    return <p role="alert" className="text-sm text-destructive">Não foi possível carregar as cópias de segurança.</p>;
  }
  if (!config.data) return <div className="h-64 animate-pulse rounded-lg border bg-muted/30" />;
  return (
    <div className="space-y-6">
      <BackupScheduleCard config={config.data} />
      <BackupExportCard passphraseSet={config.data.passphraseSet} />
      <BackupRestoreCard />
    </div>
  );
}
