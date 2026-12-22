import { Radar, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { allAddresses, type DiscoveredPeer } from "@/lib/mesh";
import { duplicatedNames, type DiscoveryCandidate } from "@/lib/peerCandidates";
import { EmptyState } from "@/components/bindnets/EmptyState";

interface DiscoveredPeersDialogProps {
  candidates: DiscoveryCandidate[];
  loading: boolean;
  addingChannels: boolean;
  onAddChannels: (addresses: string[]) => void;
  scanning: boolean;
  onClose: () => void;
  onRescan: () => void;
  onSelect: (peer: DiscoveredPeer, address: string) => void;
}

// Um cartão por servidor encontrado: os vários IPs do mesmo servidor
// (mesmo fingerprint) aparecem juntos. Servidor novo: o operador escolhe o
// IP e configura. Servidor já vinculado: os IPs que faltam entram como
// canais extra, e o nó local decide qual canal usar.
export function DiscoveredPeersDialog(props: DiscoveredPeersDialogProps) {
  const { candidates, loading, scanning, onClose, onRescan, onSelect } = props;
  const sameName = duplicatedNames(candidates.map((candidate) => candidate.peer));
  return (
    <div className="fixed inset-0 z-40 flex items-end bg-background/70 p-4 backdrop-blur-sm sm:items-center sm:justify-center">
      <div className="max-h-[90vh] w-full overflow-y-auto rounded-lg border bg-card p-5 shadow-xl sm:max-w-xl">
        <div className="mb-5 flex items-start justify-between gap-4">
          <div>
            <h2 className="font-semibold">Bindnets encontrados</h2>
            <p className="mt-1 text-sm text-muted-foreground">Selecione um servidor para configurar.</p>
          </div>
          <Button variant="ghost" size="icon" onClick={onClose} aria-label="Fechar">
            <X className="h-4 w-4" />
          </Button>
        </div>

        {loading ? (
          <div className="h-24 animate-pulse rounded-md border bg-muted/30" />
        ) : candidates.length === 0 ? (
          <EmptyState label="Nenhum novo Bindnet encontrado." />
        ) : (
          <div className="space-y-2">
            {candidates.map(({ peer, linked, missing }) => {
              const addresses = allAddresses(peer);
              return (
                <div
                  key={peer.fingerprint || peer.address}
                  className="flex flex-col gap-3 rounded-md border px-3 py-3 sm:flex-row sm:items-center sm:justify-between"
                >
                  <div className="min-w-0 space-y-1">
                    <p className="truncate text-sm font-medium">
                      {peer.nodeName || peer.address}
                      {linked && <span className="ml-2 text-xs font-normal text-sky-600 dark:text-sky-400">já vinculado</span>}
                    </p>
                    {peer.domains && peer.domains.length > 0 && (
                      <p className="truncate text-xs text-muted-foreground">{peer.domains.join(", ")}</p>
                    )}
                    {peer.fingerprint && (
                      <p className="truncate text-xs text-muted-foreground">fingerprint: {peer.fingerprint}</p>
                    )}
                    {sameName.has(peer.nodeName) && (
                      <p className="text-xs text-amber-600 dark:text-amber-400">
                        Outro servidor usa o mesmo nome, com fingerprint diferente.
                      </p>
                    )}
                    <div className="flex flex-wrap gap-1.5 pt-1">
                      {addresses.map((address) => (
                        <button
                          key={address}
                          type="button"
                          onClick={() => (linked ? undefined : onSelect(peer, address))}
                          disabled={linked}
                          className="rounded border px-2 py-0.5 font-mono text-xs text-muted-foreground transition enabled:hover:border-primary enabled:hover:text-primary"
                          title={linked ? (missing.includes(address) ? "Canal novo" : "Canal já configurado") : `Usar ${address}`}
                        >
                          {address}
                        </button>
                      ))}
                    </div>
                  </div>
                  {linked ? (
                    <Button size="sm" className="shrink-0" disabled={props.addingChannels} onClick={() => props.onAddChannels(missing)}>
                      Adicionar {missing.length === 1 ? "canal" : "canais"}
                    </Button>
                  ) : (
                    <Button size="sm" className="shrink-0" onClick={() => onSelect(peer, peer.address)}>
                      Selecionar
                    </Button>
                  )}
                </div>
              );
            })}
          </div>
        )}
        <div className="mt-5 flex justify-end">
          <Button variant="outline" onClick={onRescan} disabled={scanning}>
            <Radar className="h-4 w-4" />
            {scanning ? "Buscando..." : "Buscar novamente"}
          </Button>
        </div>
      </div>
    </div>
  );
}
