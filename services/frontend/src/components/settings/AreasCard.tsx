import { useEffect, useState } from "react";
import type { UseMutationResult, UseQueryResult } from "@tanstack/react-query";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { AreasPicker } from "@/components/settings/AreasPicker";
import { effectiveAreas, type AreaId } from "@/lib/areas";
import type { PanelSettings, PanelSettingsUpdate } from "@/components/settings/settings-types";

interface AreasCardProps {
  settings: UseQueryResult<PanelSettings>;
  save: UseMutationResult<unknown, unknown, PanelSettingsUpdate>;
}

// Ativa/desativa áreas inteiras do menu. Nada é apagado ao desativar: as
// funcionalidades continuam a correr, só deixam de aparecer na navegação.
export function AreasCard({ settings, save }: AreasCardProps) {
  const [selected, setSelected] = useState<AreaId[]>([]);

  useEffect(() => {
    if (settings.data) setSelected(effectiveAreas(settings.data.areas));
  }, [settings.data]);

  return (
    <Card>
      <CardHeader>
        <CardTitle>Áreas de trabalho</CardTitle>
        <CardDescription>
          Escolha as áreas que usa. O menu mostra só as funcionalidades dessas áreas; desativar uma área não para nem
          apaga nada, apenas a esconde.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <AreasPicker value={selected} onChange={setSelected} />
      </CardContent>
      <CardFooter className="justify-end border-t py-4">
        <Button
          disabled={save.isPending || selected.length === 0}
          onClick={() => save.mutate({ areas: selected })}
        >
          Salvar áreas
        </Button>
      </CardFooter>
    </Card>
  );
}
