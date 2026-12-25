import type { LucideIcon } from "lucide-react";
import { Monitor, Smartphone } from "lucide-react";
import type { FilePeer } from "@/components/files/usePeerFiles";
import { cn } from "@/lib/utils";

interface DevicePickerProps {
  label: string;
  /** A opção sem dispositivo: link e QR ao enviar, caixa ao receber. */
  general: { icon: LucideIcon; name: string; note: string };
  peers: FilePeer[];
  value: FilePeer | null;
  onChange: (peer: FilePeer | null) => void;
}

// Com quem trocar ficheiros: qualquer um, por link, ou diretamente um
// computador ou celular da malha.
export function DevicePicker({ label, general, peers, value, onChange }: DevicePickerProps) {
  return (
    <div role="radiogroup" aria-label={label} className="grid grid-cols-2 gap-2 sm:grid-cols-[repeat(auto-fill,minmax(12rem,1fr))]">
      <Option icon={general.icon} name={general.name} note={general.note} selected={value === null} onSelect={() => onChange(null)} />
      {peers.map((peer) => (
        <Option
          key={peer.id}
          icon={peer.mobile ? Smartphone : Monitor}
          name={peer.name}
          note={peer.via ? `Celular de ${peer.via}` : peer.mobile ? "Celular" : "Computador"}
          selected={value?.id === peer.id}
          onSelect={() => onChange(peer)}
        />
      ))}
    </div>
  );
}

function Option({ icon: Icon, name, note, selected, onSelect }: { icon: LucideIcon; name: string; note: string; selected: boolean; onSelect: () => void }) {
  return (
    <button
      type="button"
      role="radio"
      aria-checked={selected}
      title={name}
      onClick={onSelect}
      className={cn(
        "flex min-w-0 items-center gap-2 rounded-lg border bg-card p-2.5 text-left sm:gap-3 sm:p-3 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40",
        selected ? "border-primary bg-primary/10" : "hover:border-foreground/30",
      )}
    >
      <span className={cn("shrink-0 rounded-md bg-muted p-1.5 sm:p-2 text-muted-foreground transition-colors", selected && "bg-primary/15 text-primary")}>
        <Icon className="h-4 w-4" />
      </span>
      <span className="min-w-0">
        <span className="block truncate text-sm font-medium">{name}</span>
        <span className="block truncate text-xs text-muted-foreground">{note}</span>
      </span>
    </button>
  );
}
