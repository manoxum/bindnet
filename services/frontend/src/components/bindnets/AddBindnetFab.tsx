import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { Handshake, Plus, Radar } from "lucide-react";
import { api, ApiError } from "@/lib/api";
import { cn } from "@/lib/utils";
import { allAddresses, isGatewayAddress, type DiscoveredPeer } from "@/lib/mesh";
import type { Pairing } from "@/lib/pairing";
import { discoveryCandidates } from "@/lib/peerCandidates";
import { DiscoveredPeersDialog } from "@/components/bindnets/DiscoveredPeersDialog";
import { PairingRequestDialog } from "@/components/bindnets/PairingRequestDialog";

function errorMessage(error: unknown, fallback: string) {
  return error instanceof ApiError || error instanceof Error ? error.message : fallback;
}

interface RequestTarget {
  address: string;
  channels: string[];
  name?: string;
}

// Juntar um Bindnet à malha é sempre um pedido de emparelhamento: à mão
// (IP:porta ou URL do gateway Pangolin) ou a partir da busca na rede.
export function AddBindnetFab({ pairings = [] }: { pairings?: Pairing[] }) {
  const queryClient = useQueryClient();
  const [menuOpen, setMenuOpen] = useState(false);
  const [searchOpen, setSearchOpen] = useState(false);
  const [target, setTarget] = useState<RequestTarget | null>(null);

  const discovered = useQuery<DiscoveredPeer[]>({
    queryKey: ["dns", "peers"],
    queryFn: () => api.get<DiscoveredPeer[]>("/dns/peers"),
    enabled: searchOpen,
  });

  const scanPeers = useMutation({
    mutationFn: () => api.post<DiscoveredPeer[]>("/dns/peers/search"),
    onSuccess: (peers) => {
      queryClient.setQueryData(["dns", "peers"], peers);
      toast.success("Busca de Bindnets concluída.");
    },
    onError: (error) => toast.error(errorMessage(error, "Falha ao buscar Bindnets")),
  });

  const refreshSearch = async () => {
    setMenuOpen(false);
    setSearchOpen(true);
    await scanPeers.mutateAsync();
  };

  const openRequest = (next: RequestTarget) => {
    setMenuOpen(false);
    setSearchOpen(false);
    setTarget(next);
  };

  const fromSearch = (peer: DiscoveredPeer) => {
    const channels = allAddresses(peer);
    const direct = channels.find((address) => !isGatewayAddress(address));
    openRequest({ address: direct ?? channels[0] ?? peer.address, channels, name: peer.nodeName });
  };

  return (
    <>
      <div className="fixed bottom-6 right-6 z-30 flex flex-col items-end gap-3">
        {menuOpen && (
          <div className="w-60 rounded-lg border bg-card p-2 shadow-xl">
            <button
              type="button"
              onClick={() => openRequest({ address: "", channels: [] })}
              className="flex w-full items-center gap-2 rounded-md px-3 py-2 text-sm transition hover:bg-accent"
            >
              <Handshake className="h-4 w-4" />
              Pedir emparelhamento
            </button>
            <button
              type="button"
              onClick={() => void refreshSearch()}
              className="flex w-full items-center gap-2 rounded-md px-3 py-2 text-sm transition hover:bg-accent"
              disabled={scanPeers.isPending}
            >
              <Radar className="h-4 w-4" />
              {scanPeers.isPending ? "Buscando..." : "Fazer busca"}
            </button>
          </div>
        )}
        <button
          type="button"
          onClick={() => setMenuOpen((current) => !current)}
          className="flex h-14 w-14 items-center justify-center rounded-full bg-primary text-primary-foreground shadow-lg shadow-primary/25 transition hover:-translate-y-0.5 hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          aria-label="Ações de Bindnet"
        >
          <Plus className={cn("h-6 w-6 transition", menuOpen && "rotate-45")} />
        </button>
      </div>

      {target && (
        <PairingRequestDialog
          initialAddress={target.address}
          channels={target.channels}
          peerName={target.name}
          onClose={() => setTarget(null)}
        />
      )}

      {searchOpen && (
        <DiscoveredPeersDialog
          candidates={discoveryCandidates(discovered.data, pairings)}
          loading={scanPeers.isPending || discovered.isLoading}
          scanning={scanPeers.isPending}
          onClose={() => setSearchOpen(false)}
          onRescan={() => void scanPeers.mutateAsync()}
          onSelect={fromSearch}
        />
      )}
    </>
  );
}
