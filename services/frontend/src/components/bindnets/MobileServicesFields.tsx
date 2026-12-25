import { useState } from "react";
import { Input } from "@/components/ui/input";
import { useMobileServices, type MobileService } from "@/lib/mobileInvite";

const kindText: Record<MobileService["kind"], string> = { local: "local", exposed: "exposto na malha", mesh: "de outro Bindnet" };

interface MobileServicesFieldsProps {
  all: boolean;
  services: string[];
  onChange: (all: boolean, services: string[]) => void;
}

// O que um celular pode usar: tudo o que este computador resolve (também o que
// aparecer depois) ou só os nomes marcados.
export function MobileServicesFields({ all, services, onChange }: MobileServicesFieldsProps) {
  const catalog = useMobileServices();
  const [search, setSearch] = useState("");
  const names = catalog.data ?? [];
  const visible = names.filter((service) => service.name.includes(search.trim().toLowerCase()));
  const toggle = (name: string) => onChange(false, services.includes(name) ? services.filter((item) => item !== name) : [...services, name]);

  return (
    <div className="space-y-2 pt-1 text-sm">
      <label className="flex items-start gap-2">
        <input type="radio" name="mobile-services" className="mt-1" checked={all} onChange={() => onChange(true, services)} />
        <span>
          Tudo o que este computador resolve ({names.length})
          <span className="block text-xs text-muted-foreground">Inclui os nomes locais (.local.com e outros), o painel e os serviços que aparecerem depois.</span>
        </span>
      </label>
      <label className="flex items-center gap-2">
        <input type="radio" name="mobile-services" checked={!all} onChange={() => onChange(false, services)} />
        Só os que eu escolher{!all && ` (${services.length})`}
      </label>
      {!all && (
        <div className="space-y-2">
          <Input value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Procurar serviço" aria-label="Procurar serviço" />
          <div className="max-h-48 space-y-1 overflow-y-auto rounded-md border p-2">
            {visible.length === 0 && <p className="text-xs text-muted-foreground">Nenhum serviço encontrado.</p>}
            {visible.map((service) => (
              <label key={service.name} className="flex items-center gap-2">
                <input type="checkbox" checked={services.includes(service.name)} onChange={() => toggle(service.name)} />
                <span className="truncate font-mono text-xs">{service.name}</span>
                <span className="ml-auto shrink-0 text-xs text-muted-foreground">{kindText[service.kind]}</span>
              </label>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
