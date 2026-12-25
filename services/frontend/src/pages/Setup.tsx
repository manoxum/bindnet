import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { SetupStepper } from "@/components/setup/SetupStepper";
import { SetupAreasStep } from "@/components/setup/SetupAreasStep";
import { SetupHotspotStep } from "@/components/setup/SetupHotspotStep";
import { SetupDnsStep } from "@/components/setup/SetupDnsStep";
import { SetupStatusStep } from "@/components/setup/SetupStatusStep";
import { SetupSystemStep, type SetupSystemData } from "@/components/setup/SetupSystemStep";
import type { ConfigForm } from "@/components/hotspot/hotspot-schema";
import type { AreaId } from "@/lib/areas";
import { BrandMark } from "@/components/BrandMark";

type StepId = "areas" | "hotspot" | "dns" | "system" | "status";

const stepLabels: Record<StepId, string> = {
  areas: "Áreas",
  hotspot: "Hotspot",
  dns: "DNS",
  system: "Sistema",
  status: "Status",
};

// O passo do hotspot só aparece se a área "Rede local" for escolhida.
function stepsFor(areas: AreaId[] | undefined): StepId[] {
  const withHotspot = !areas || areas.includes("network");
  return withHotspot ? ["areas", "hotspot", "dns", "system", "status"] : ["areas", "dns", "system", "status"];
}

export function SetupPage() {
  const [index, setIndex] = useState(0);
  const [areas, setAreas] = useState<AreaId[] | undefined>();
  const [hotspotData, setHotspotData] = useState<ConfigForm | undefined>();
  const [dnsTlds, setDnsTlds] = useState<string[] | undefined>();
  const [system, setSystem] = useState<SetupSystemData | undefined>();
  const navigate = useNavigate();

  const steps = stepsFor(areas);
  const step = steps[index];
  const next = () => setIndex((current) => current + 1);
  const back = () => setIndex((current) => Math.max(0, current - 1));

  return (
    <div className="flex min-h-screen items-start justify-center bg-shell p-4 py-8 sm:items-center">
      <div className="w-full max-w-2xl space-y-6">
        <div className="space-y-1 text-center">
          <BrandMark className="mx-auto mb-3 h-11 w-11" />
          <h1 className="text-xl font-semibold tracking-tight sm:text-2xl">Configuração inicial do bindnet</h1>
          <p className="text-sm text-muted-foreground">
            Escolha as áreas que vai usar e configure o essencial — tudo é salvo e aplicado só no último passo.
          </p>
        </div>
        <SetupStepper steps={steps.map((id) => stepLabels[id])} currentStep={index} />
        {step === "areas" && (
          <SetupAreasStep
            initialAreas={areas}
            onNext={(selected) => {
              setAreas(selected);
              if (!selected.includes("network")) setHotspotData(undefined);
              next();
            }}
          />
        )}
        {step === "hotspot" && (
          <SetupHotspotStep
            initialData={hotspotData}
            onNext={(data) => {
              setHotspotData(data);
              next();
            }}
            onSkip={next}
          />
        )}
        {step === "dns" && (
          <SetupDnsStep
            initialTlds={dnsTlds}
            onNext={(tlds) => {
              setDnsTlds(tlds);
              next();
            }}
            onSkip={next}
            onBack={back}
          />
        )}
        {step === "system" && (
          <SetupSystemStep
            initialData={system}
            onNext={(data) => {
              setSystem(data);
              next();
            }}
            onBack={back}
          />
        )}
        {step === "status" && (
          <SetupStatusStep
            hotspotData={hotspotData}
            areas={areas}
            dnsTlds={dnsTlds}
            system={system}
            onDone={() => navigate("/", { replace: true })}
            onBack={back}
          />
        )}
      </div>
    </div>
  );
}
