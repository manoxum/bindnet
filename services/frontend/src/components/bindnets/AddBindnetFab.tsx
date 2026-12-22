import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { Plus, Radar } from "lucide-react";
import { api, ApiError } from "@/lib/api";
import { cn } from "@/lib/utils";
import {
  allAddresses,
  type BindnetNode,
  type DiscoveredPeer,
  isValidPeerAddress,
  joinPeers,
  normalizePeerAddress,
  remoteRouteMode,
  splitPeers,
} from "@/lib/mesh";
import { discoveryCandidates } from "@/lib/peerCandidates";
import { AddBindnetForm, type RemoteMode } from "@/components/bindnets/AddBindnetForm";
import { DiscoveredPeersDialog } from "@/components/bindnets/DiscoveredPeersDialog";

function errorMessage(error: unknown, fallback: string) {
  return error instanceof ApiError || error instanceof Error ? error.message : fallback;
}

export function AddBindnetFab({ config, nodes = [] }: { config?: Record<string, string>; nodes?: BindnetNode[] }) {
  const queryClient = useQueryClient();
  const [open, setOpen] = useState(false);
  const [menuOpen, setMenuOpen] = useState(false);
  const [searchOpen, setSearchOpen] = useState(false);
  const [address, setAddress] = useState("");
  const [channels, setChannels] = useState<string[]>([]);
  const [remoteMode, setRemoteMode] = useState<RemoteMode>("auto");
  const [remotePeers, setRemotePeers] = useState("");

  const discovered = useQuery<DiscoveredPeer[]>({
    queryKey: ["dns", "peers"],
    queryFn: () => api.get<DiscoveredPeer[]>("/dns/peers"),
    enabled: searchOpen,
  });

  const scanPeers = useMutation({
    mutationFn: () => api.post<DiscoveredPeer[]>("/dns/peers/search"),
    onSuccess: (peers) => {
      queryClient.setQueryData(["dns", "peers"], peers);
      queryClient.invalidateQueries({ queryKey: ["bindnets", "mesh"] });
      queryClient.invalidateQueries({ queryKey: ["dns", "routes"] });
      toast.success("Busca de Bindnets concluída.");
    },
    onError: (error) => toast.error(errorMessage(error, "Falha ao buscar Bindnets")),
  });

  const refreshSearch = async () => {
    setMenuOpen(false);
    setSearchOpen(true);
    await scanPeers.mutateAsync();
  };

  const candidates = discoveryCandidates(discovered.data, config, nodes);

  // Acrescenta endereços aos peers diretos. Um IP novo de um servidor já
  // vinculado é um canal extra: o dns-provider agrupa-os pelo fingerprint.
  const saveAddresses = async (addresses: string[], mode?: RemoteMode) => {
    const next = splitPeers(config?.DISCOVER_CONFIGURED_PEERS).map(normalizePeerAddress);
    for (const item of addresses.map(normalizePeerAddress)) {
      if (item && !next.includes(item)) next.push(item);
    }
    await api.patch("/dns/config", { DISCOVER_CONFIGURED_PEERS: joinPeers(next), ...(mode ? { DISCOVER_REMOTE_ROUTES: mode } : {}) });
    await api.post("/dns/apply");
  };

  const addChannels = useMutation({
    mutationFn: (addresses: string[]) => saveAddresses(addresses),
    onSuccess: () => {
      toast.success("Canais adicionados.");
      queryClient.invalidateQueries({ queryKey: ["dns", "config"] });
      queryClient.invalidateQueries({ queryKey: ["bindnets", "mesh"] });
    },
    onError: (error) => toast.error(errorMessage(error, "Falha ao adicionar canais")),
  });

  const addPeer = useMutation({
    mutationFn: async () => {
      const peers = splitPeers(config?.DISCOVER_CONFIGURED_PEERS).map(normalizePeerAddress);
      const direct = channels.length > 0 ? channels.map(normalizePeerAddress) : [normalizePeerAddress(address)];
      if (!direct[0]) throw new Error("Informe o endereço do Bindnet.");
      if (direct.some((item) => !isValidPeerAddress(item)))
        throw new Error("Use host:porta ou o endereço do gateway Pangolin (https://dominio).");
      if (direct.every((item) => peers.includes(item))) throw new Error("Este Bindnet já está na lista.");
      const extras = remoteMode === "manual" ? splitPeers(remotePeers).map(normalizePeerAddress) : [];
      if (extras.some((item) => !isValidPeerAddress(item)))
        throw new Error("Use host:porta ou https://dominio em todos os vizinhos remotos.");

      await saveAddresses([...direct, ...extras], remoteMode);
    },
    onSuccess: () => {
      toast.success("Bindnet adicionado.");
      setOpen(false);
      setSearchOpen(false);
      queryClient.invalidateQueries({ queryKey: ["dns", "config"] });
      queryClient.invalidateQueries({ queryKey: ["bindnets", "mesh"] });
    },
    onError: (error) => toast.error(errorMessage(error, "Falha ao adicionar Bindnet")),
  });

  const openForm = (initial: string, serverChannels: string[]) => {
    setMenuOpen(false);
    setSearchOpen(false);
    setAddress(initial);
    setChannels(serverChannels);
    setRemoteMode(remoteRouteMode(config));
    setRemotePeers("");
    setOpen(true);
  };

  return (
    <>
      <div className="fixed bottom-6 right-6 z-30 flex flex-col items-end gap-3">
        {menuOpen && (
          <div className="w-56 rounded-lg border bg-card p-2 shadow-xl">
            <button
              type="button"
              onClick={() => openForm("", [])}
              className="flex w-full items-center gap-2 rounded-md px-3 py-2 text-sm transition hover:bg-accent"
            >
              <Plus className="h-4 w-4" />
              Adicionar manualmente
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

      {open && (
        <AddBindnetForm
          address={address}
          onAddressChange={setAddress}
          channels={channels}
          remoteMode={remoteMode}
          onRemoteModeChange={setRemoteMode}
          remotePeers={remotePeers}
          onRemotePeersChange={setRemotePeers}
          pending={addPeer.isPending}
          onSubmit={() => addPeer.mutate()}
          onClose={() => setOpen(false)}
        />
      )}

      {searchOpen && (
        <DiscoveredPeersDialog
          candidates={candidates}
          loading={scanPeers.isPending || discovered.isLoading}
          scanning={scanPeers.isPending}
          onClose={() => setSearchOpen(false)}
          onRescan={() => void scanPeers.mutateAsync()}
          onSelect={(peer) => openForm(peer.address, allAddresses(peer))}
          addingChannels={addChannels.isPending}
          onAddChannels={(addresses) => addChannels.mutate(addresses)}
        />
      )}
    </>
  );
}
