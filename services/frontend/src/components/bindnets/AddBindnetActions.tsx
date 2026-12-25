import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { Handshake, Radar } from "lucide-react";
import { Button } from "@/components/ui/button";
import { api, ApiError } from "@/lib/api";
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
export function AddBindnetActions({ pairings = [] }: { pairings?: Pairing[] }) {
  const queryClient = useQueryClient();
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
    setSearchOpen(true);
    await scanPeers.mutateAsync();
  };

  const openRequest = (next: RequestTarget) => {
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
      <Button size="sm" variant="outline" className="flex-1 sm:flex-none" disabled={scanPeers.isPending} onClick={() => void refreshSearch()}>
        <Radar className="h-4 w-4" />
        {scanPeers.isPending ? "A procurar…" : "Procurar na rede"}
      </Button>
      <Button size="sm" className="flex-1 sm:flex-none" onClick={() => openRequest({ address: "", channels: [] })}>
        <Handshake className="h-4 w-4" />
        Emparelhar
      </Button>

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
