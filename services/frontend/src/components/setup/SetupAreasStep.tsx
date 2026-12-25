import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { AreasPicker } from "@/components/settings/AreasPicker";
import { allAreaIds, type AreaId } from "@/lib/areas";

interface SetupAreasStepProps {
  initialAreas?: AreaId[];
  onNext: (areas: AreaId[]) => void;
}

// Primeiro passo do assistente: o operador diz em que áreas vai trabalhar e o
// painel passa a mostrar só essas (as outras ativam-se em Configurações).
export function SetupAreasStep({ initialAreas, onNext }: SetupAreasStepProps) {
  const [selected, setSelected] = useState<AreaId[]>(initialAreas ?? allAreaIds);

  return (
    <Card>
      <CardHeader>
        <CardTitle>O que pretende fazer com o Bindnet?</CardTitle>
        <CardDescription>
          Escolha as áreas que vai usar. Pode ativar as outras mais tarde em Configurações.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <AreasPicker value={selected} onChange={setSelected} />
      </CardContent>
      <CardFooter className="justify-end border-t py-4">
        <Button disabled={selected.length === 0} onClick={() => onNext(selected)}>
          Continuar
        </Button>
      </CardFooter>
    </Card>
  );
}
