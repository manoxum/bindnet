import { AreasCard } from "@/components/settings/AreasCard";
import { CaCommonNameCard } from "@/components/settings/CaCommonNameCard";
import { TimezoneCard } from "@/components/settings/TimezoneCard";
import { useSettings } from "@/components/settings/useSettings";
import { usePageHeader } from "@/hooks/usePageHeader";

export function SettingsPage() {
  usePageHeader({
    title: "Configurações",
    description: "Ajustes do painel que antes viviam no arquivo .env do servidor.",
  });

  const { settings, save } = useSettings();

  return (
    <div className="space-y-6">
      <p className="text-sm text-muted-foreground">
        Estes valores ficam guardados no banco de dados, não em arquivo de ambiente — editar aqui é o único caminho.
      </p>

      <AreasCard settings={settings} save={save} />
      <CaCommonNameCard settings={settings} save={save} />
      <TimezoneCard settings={settings} save={save} />
    </div>
  );
}
