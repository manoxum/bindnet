import { useEffect, useState } from "react";
import { ShieldBan } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import { GlobalFilterCategories } from "@/components/filters/GlobalFilterCategories";
import { parseDomainList, useGlobalFilter } from "@/components/filters/useGlobalFilter";

// Bloqueio de anúncios/rastreadores para qualquer cliente que use o DNS do
// Bindnet, não só para dispositivos do hotspot com plano de conteúdo.
export function GlobalFilterCard() {
  const { filter, categories, save } = useGlobalFilter();
  const [enabled, setEnabled] = useState(false);
  const [selected, setSelected] = useState<string[]>([]);
  const [blockText, setBlockText] = useState("");
  const [allowText, setAllowText] = useState("");

  useEffect(() => {
    if (!filter.data) return;
    setEnabled(filter.data.enabled);
    setSelected(filter.data.blockCategories);
    setBlockText(filter.data.blockDomains.join("\n"));
    setAllowText(filter.data.allowDomains.join("\n"));
  }, [filter.data]);

  return (
    <Card>
      <CardHeader className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
        <div className="space-y-1.5">
          <CardTitle className="flex items-center gap-2">
            <ShieldBan className="h-5 w-5 text-primary" />
            Bloqueio de anúncios e rastreadores
          </CardTitle>
          <CardDescription>
            Vale para todos os clientes que usam o DNS do Bindnet: dispositivos do hotspot e aparelhos da LAN que
            tenham o IP deste servidor como DNS. Domínios bloqueados recebem NXDOMAIN; o «permitir» de um plano de
            conteúdo de um dispositivo vence este filtro.
          </CardDescription>
        </div>
        <div className="flex items-center gap-2">
          <Switch id="global-filter-enabled" checked={enabled} onCheckedChange={setEnabled} />
          <Label htmlFor="global-filter-enabled">{enabled ? "Ativo" : "Desligado"}</Label>
        </div>
      </CardHeader>
      <CardContent className="space-y-5">
        <GlobalFilterCategories categories={categories.data ?? []} selected={selected} onChange={setSelected} />
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="space-y-2">
            <Label htmlFor="global-block">Bloquear também (um domínio por linha)</Label>
            <Textarea id="global-block" rows={6} value={blockText} onChange={(e) => setBlockText(e.target.value)} placeholder="ex.: telemetria.exemplo.com" />
          </div>
          <div className="space-y-2">
            <Label htmlFor="global-allow">Nunca bloquear (lista de exceções)</Label>
            <Textarea id="global-allow" rows={6} value={allowText} onChange={(e) => setAllowText(e.target.value)} placeholder="ex.: site-que-partiu.com" />
          </div>
        </div>
        <p className="text-xs text-muted-foreground">Cada domínio cobre também os seus subdomínios.</p>
      </CardContent>
      <CardFooter className="justify-end border-t pt-4">
        <Button
          disabled={save.isPending || !filter.data}
          onClick={() =>
            save.mutate({
              enabled,
              blockCategories: selected,
              blockDomains: parseDomainList(blockText),
              allowDomains: parseDomainList(allowText),
            })
          }
        >
          Guardar filtro
        </Button>
      </CardFooter>
    </Card>
  );
}
