import { Check, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { cn } from "@/lib/utils";

export type RemoteMode = "auto" | "manual";

interface AddBindnetFormProps {
  address: string;
  onAddressChange: (value: string) => void;
  /** IPs do servidor encontrado na busca: todos são registados como canais. */
  channels: string[];
  remoteMode: RemoteMode;
  onRemoteModeChange: (value: RemoteMode) => void;
  remotePeers: string;
  onRemotePeersChange: (value: string) => void;
  pending: boolean;
  onSubmit: () => void;
  onClose: () => void;
}

const remoteModes: Array<[RemoteMode, string]> = [
  ["auto", "Pegar automaticamente"],
  ["manual", "Adicionar à mão"],
];

export function AddBindnetForm(props: AddBindnetFormProps) {
  const { address, channels, remoteMode, pending } = props;
  return (
    <div className="fixed inset-0 z-40 flex items-end bg-background/70 p-4 backdrop-blur-sm sm:items-center sm:justify-center">
      <div className="w-full rounded-lg border bg-card p-5 shadow-xl sm:max-w-md">
        <div className="mb-5 flex items-start justify-between gap-4">
          <div>
            <h2 className="font-semibold">Adicionar Bindnet</h2>
            <p className="mt-1 text-sm text-muted-foreground">Peer direto e vizinhos remotos.</p>
          </div>
          <Button variant="ghost" size="icon" onClick={props.onClose} aria-label="Fechar">
            <X className="h-4 w-4" />
          </Button>
        </div>
        <div className="space-y-4">
          {channels.length > 0 ? (
            <div className="space-y-2">
              <Label>Canais deste servidor</Label>
              <div className="flex flex-wrap gap-1.5">
                {channels.map((channel) => (
                  <span key={channel} className="rounded border px-2 py-0.5 font-mono text-xs text-muted-foreground">
                    {channel}
                  </span>
                ))}
              </div>
              <p className="text-xs text-muted-foreground">
                Todos são registados. O Bindnet usa o canal que responde melhor e passa para o seguinte se um ficar indisponível.
              </p>
            </div>
          ) : (
            <div className="space-y-2">
              <Label htmlFor="bindnet-peer">Peer direto</Label>
              <Input
                id="bindnet-peer"
                autoFocus
                placeholder="10.0.0.2:8531 ou https://bindnet.exemplo.com"
                value={address}
                onChange={(event) => props.onAddressChange(event.target.value)}
                onKeyDown={(event) => {
                  if (event.key === "Enter" && remoteMode === "auto") {
                    event.preventDefault();
                    props.onSubmit();
                  }
                }}
              />
              <p className="text-xs text-muted-foreground">
                Na mesma rede, use IP e porta. À distância, use o endereço do túnel Pangolin que o outro Bindnet escolheu como entrada.
              </p>
            </div>
          )}

          <div className="grid gap-2">
            <Label>Vizinhos remotos</Label>
            <div className="grid gap-2 sm:grid-cols-2">
              {remoteModes.map(([value, label]) => {
                const active = remoteMode === value;
                return (
                  <button
                    key={value}
                    type="button"
                    onClick={() => props.onRemoteModeChange(value)}
                    className={cn(
                      "flex min-h-10 items-center justify-between rounded-md border px-3 py-2 text-left text-sm transition",
                      active ? "border-primary bg-primary/10 text-primary" : "hover:bg-accent",
                    )}
                  >
                    <span>{label}</span>
                    {active && <Check className="h-4 w-4" />}
                  </button>
                );
              })}
            </div>
          </div>

          {remoteMode === "manual" && (
            <div className="space-y-2">
              <Label htmlFor="bindnet-remote-peers">Vizinhos remotos</Label>
              <textarea
                id="bindnet-remote-peers"
                className="min-h-24 w-full resize-y rounded-md border border-input bg-transparent px-3 py-2 text-sm shadow-sm transition-colors placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                placeholder="10.0.1.2:8531, https://bindnet.exemplo.com"
                value={props.remotePeers}
                onChange={(event) => props.onRemotePeersChange(event.target.value)}
              />
            </div>
          )}
        </div>
        <div className="mt-5 flex justify-end gap-2">
          <Button variant="outline" onClick={props.onClose}>
            Cancelar
          </Button>
          <Button onClick={props.onSubmit} disabled={pending}>
            Adicionar
          </Button>
        </div>
      </div>
    </div>
  );
}
