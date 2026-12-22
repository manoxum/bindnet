import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from "@/components/ui/card";
import { TimezoneSelect } from "@/components/settings/TimezoneSelect";
import type { useSettings } from "@/components/settings/useSettings";

interface TimezoneCardProps {
  settings: ReturnType<typeof useSettings>["settings"];
  save: ReturnType<typeof useSettings>["save"];
}

export function TimezoneCard({ settings, save }: TimezoneCardProps) {
  const [timezone, setTimezone] = useState("UTC");

  useEffect(() => {
    if (settings.data) setTimezone(settings.data.timezone || "UTC");
  }, [settings.data]);

  return (
    <Card>
      <CardHeader>
        <CardTitle>Fuso horário</CardTitle>
        <CardDescription>
          Usado pelo backend do painel para datas e registos. Antes vinha da variável TZ do .env.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="space-y-2">
          <Label htmlFor="timezone">Fuso horário de operação</Label>
          <TimezoneSelect id="timezone" value={timezone} onChange={setTimezone} disabled={settings.isLoading} />
        </div>
        <Button onClick={() => save.mutate({ timezone })} disabled={save.isPending || settings.isLoading}>
          Salvar
        </Button>
      </CardContent>
    </Card>
  );
}
