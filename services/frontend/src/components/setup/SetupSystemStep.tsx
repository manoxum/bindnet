import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Card, CardContent, CardHeader, CardTitle, CardDescription, CardFooter } from "@/components/ui/card";
import { TimezoneSelect } from "@/components/settings/TimezoneSelect";
import { useDnsQueries } from "@/components/dns/useDnsQueries";
import { browserTimezone } from "@/lib/timezones";

export interface SetupSystemData {
  timezone: string;
  /** Zonas da malha de descoberta (DOMAINS); vazio desliga o discover mode. */
  domains: string;
  nodeName: string;
}

interface SetupSystemStepProps {
  initialData?: SetupSystemData;
  onNext: (data: SetupSystemData) => void;
  onBack: () => void;
}

// Fuso horário e malha de descoberta saíram do .env: são pedidos aqui e
// gravados no banco só no último passo, junto com o resto do assistente.
export function SetupSystemStep({ initialData, onNext, onBack }: SetupSystemStepProps) {
  const { config } = useDnsQueries();
  const [timezone, setTimezone] = useState(initialData?.timezone ?? browserTimezone());
  const [domains, setDomains] = useState(initialData?.domains ?? "");
  const [nodeName, setNodeName] = useState(initialData?.nodeName ?? "");

  useEffect(() => {
    if (!initialData && config.data) {
      setDomains(config.data.DOMAINS ?? "");
      setNodeName(config.data.DISCOVER_NODE_NAME ?? "");
    }
  }, [config.data, initialData]);

  return (
    <Card>
      <CardHeader>
        <CardTitle>Sistema e malha de descoberta</CardTitle>
        <CardDescription>
          Fuso horário de operação e participação na malha entre servidores Bindnet (discover mode). Nada é salvo
          antes do último passo.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="space-y-2">
          <Label htmlFor="setup-timezone">Fuso horário</Label>
          <TimezoneSelect id="setup-timezone" value={timezone} onChange={setTimezone} />
        </div>
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="space-y-2">
            <Label htmlFor="setup-domains">Zonas da malha (DOMAINS)</Label>
            <Input
              id="setup-domains"
              placeholder="ex.: costa.bnet (vazio desliga)"
              value={domains}
              onChange={(e) => setDomains(e.target.value)}
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="setup-node">Nome deste servidor</Label>
            <Input
              id="setup-node"
              placeholder="ex.: servidor-a"
              value={nodeName}
              onChange={(e) => setNodeName(e.target.value)}
            />
          </div>
        </div>
        <p className="text-xs text-muted-foreground">
          Sem zonas, este Bindnet funciona sozinho (sem discover mode). Pode ativar depois em DNS → Malha de descoberta.
        </p>
      </CardContent>
      <CardFooter className="justify-between gap-2 border-t pt-4">
        <Button variant="outline" onClick={onBack}>
          Voltar
        </Button>
        <Button onClick={() => onNext({ timezone, domains: domains.trim(), nodeName: nodeName.trim() })}>
          Próximo
        </Button>
      </CardFooter>
    </Card>
  );
}
