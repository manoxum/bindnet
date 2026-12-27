import { Label } from "@/components/ui/label";
import { SelectNative } from "@/components/ui/select-native";
import { Switch } from "@/components/ui/switch";
import { MobileServicesFields } from "@/components/bindnets/MobileServicesFields";
import { useMeshExposures } from "@/lib/exposures";
import { offerValidityOptions, validityOptions } from "@/lib/pairing";

export interface TermsState {
  offerEnabled: boolean;
  offerServices: string[];
  /** Celular: libertar tudo o que este computador resolve. */
  offerAll?: boolean;
  consume: boolean;
  validityHours: number;
  /** Validade só dos serviços oferecidos; 0 = a do emparelhamento. */
  offerHours?: number;
}

interface PairingTermsFieldsProps {
  value: TermsState;
  onChange: (value: TermsState) => void;
  peerName: string;
  /** Ao aceitar: o outro não pediu para usar os meus serviços. */
  offerLocked?: boolean;
  /** Ao aceitar: o outro não oferece serviços. */
  consumeLocked?: boolean;
  /** O outro lado é um celular: só usa serviços, e pode receber todos. */
  mobile?: boolean;
}

// Termos que cada lado decide, ao emitir e ao aceitar: o que oferece (e que
// serviços expostos), se usa os serviços do outro e por quanto tempo.
// A direção resulta das duas escolhas (só entrada, só saída, bidirecional).
export function PairingTermsFields({ value, onChange, peerName, offerLocked, consumeLocked, mobile }: PairingTermsFieldsProps) {
  const exposures = useMeshExposures();
  const services = exposures.data?.exposures ?? [];
  const set = (patch: Partial<TermsState>) => onChange({ ...value, ...patch });
  const toggleService = (fqdn: string) =>
    set({
      offerServices: value.offerServices.includes(fqdn)
        ? value.offerServices.filter((item) => item !== fqdn)
        : [...value.offerServices, fqdn],
    });

  const allSelected = services.length > 0 && services.every((service) => value.offerServices.includes(service.fqdn));
  const toggleAll = () => set({ offerServices: allSelected ? [] : services.map((service) => service.fqdn) });

  return (
    <div className="space-y-4">
      <div className="space-y-2 rounded-md border p-3">
        <div className="flex items-center justify-between gap-3">
          <Label htmlFor="pairing-offer" className="leading-snug">{peerName} pode usar os meus serviços</Label>
          <Switch
            id="pairing-offer"
            checked={value.offerEnabled}
            disabled={offerLocked}
            onCheckedChange={(offerEnabled) => set({ offerEnabled })}
          />
        </div>
        {offerLocked && <p className="text-xs text-muted-foreground">{peerName} não pediu para usar os seus serviços.</p>}
        {value.offerEnabled && mobile && (
          <MobileServicesFields
            all={value.offerAll ?? false}
            services={value.offerServices}
            onChange={(offerAll, offerServices) => set({ offerAll, offerServices })}
          />
        )}
        {value.offerEnabled && !mobile && (
          <div className="max-h-40 space-y-1 overflow-y-auto pt-1">
            {services.length > 0 && (
              <label className="flex items-center gap-2 border-b pb-1 text-sm font-medium">
                <input type="checkbox" checked={allSelected} onChange={toggleAll} />
                Marcar todos ({services.length})
              </label>
            )}
            {services.length === 0 && (
              <p className="text-xs text-muted-foreground">Nenhum serviço exposto na malha. Exponha um serviço na aba Serviços do nó local.</p>
            )}
            {services.map((service) => (
              <label key={service.fqdn} className="flex items-center gap-2 text-sm">
                <input type="checkbox" checked={value.offerServices.includes(service.fqdn)} onChange={() => toggleService(service.fqdn)} />
                <span className="truncate font-mono text-xs">{service.fqdn}</span>
                <span className="truncate text-xs text-muted-foreground">({service.service})</span>
              </label>
            ))}
          </div>
        )}
        {value.offerEnabled && (
          <div className="space-y-2 pt-1">
            <Label htmlFor="pairing-offer-validity">Os serviços valem por</Label>
            <SelectNative id="pairing-offer-validity" value={value.offerHours ?? 0} onChange={(event) => set({ offerHours: Number(event.target.value) })}>
              {offerValidityOptions.map(([hours, label]) => (
                <option key={hours} value={hours}>
                  {label}
                </option>
              ))}
            </SelectNative>
          </div>
        )}
      </div>
      {!mobile && <div className="space-y-2 rounded-md border p-3">
        <div className="flex items-center justify-between gap-3">
          <Label htmlFor="pairing-consume" className="leading-snug">Quero usar os serviços de {peerName}</Label>
          <Switch
            id="pairing-consume"
            checked={value.consume}
            disabled={consumeLocked}
            onCheckedChange={(consume) => set({ consume })}
          />
        </div>
        {consumeLocked && <p className="text-xs text-muted-foreground">{peerName} não oferece serviços neste pedido.</p>}
      </div>}
      <div className="space-y-2">
        <Label htmlFor="pairing-validity">Emparelhamento válido por</Label>
        <SelectNative
          id="pairing-validity"
          value={value.validityHours}
          onChange={(event) => set({ validityHours: Number(event.target.value) })}
        >
          {validityOptions.map(([hours, label]) => (
            <option key={hours} value={hours}>
              {label}
            </option>
          ))}
        </SelectNative>
        <p className="text-xs text-muted-foreground">Vale a menor validade dos dois lados. Qualquer lado pode revogar antes.</p>
      </div>
    </div>
  );
}
