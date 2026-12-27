// Emparelhamento entre Bindnets (/api/mesh/pairings): pedido, aceitação,
// ofertas de cada lado, validade e revogação.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api, ApiError } from "@/lib/api";

export type PairingStatus =
  | "pending_out"
  | "pending_in"
  | "active"
  | "expired"
  | "declined_local"
  | "declined_remote"
  | "cancelled_local"
  | "cancelled_remote"
  | "revoked_local"
  | "revoked_remote";

export interface Pairing {
  id: string;
  role: "issuer" | "receiver";
  state: string;
  status: PairingStatus;
  peerFingerprint: string;
  peerName: string;
  channels: string[];
  /** Canais acrescentados à mão (reforço de canal); a sincronização não os substitui. */
  manualChannels: string[];
  peerGateway?: string;
  /** O que este Bindnet oferece ao outro (em pending_in: o outro pediu para usar os deste). */
  offerEnabled: boolean;
  offerServices: string[];
  /** O que o outro oferece a este (em pending_out: este pediu para usar os do outro). */
  peerOfferEnabled: boolean;
  peerOfferServices: string[];
  /** Serviços da oferta que o outro Bindnet pode repartilhar a terceiros (saltos). */
  offerReshare: string[];
  /** Serviços do outro que este Bindnet pode repartilhar. */
  peerOfferReshare: string[];
  expiresAt?: string;
  peerExpiresAt?: string;
  effectiveExpiresAt?: string;
  lastContactAt?: string;
  lastError?: string;
  verificationCode?: string;
  /** App Android: só usa os serviços deste Bindnet; não tem canais nem SSH. */
  mobile?: boolean;
  /** Celular com acesso a tudo o que este computador resolve (offerServices fica vazia). */
  offerAll?: boolean;
  /** Validade própria dos serviços que ofereço; vazio = a do emparelhamento. */
  offerExpiresAt?: string;
  createdAt: string;
}

export interface PairingTerms {
  offerEnabled: boolean;
  offerServices: string[];
  /** Só para celulares: tudo o que este computador resolve, agora e depois. */
  offerAll?: boolean;
  consume: boolean;
  expiresAt?: string;
  /** Validade só dos serviços oferecidos. */
  offerExpiresAt?: string;
}

const statusText: Record<PairingStatus, string> = {
  pending_out: "pedido enviado",
  pending_in: "pedido recebido",
  active: "emparelhado",
  expired: "expirado",
  declined_local: "recusado por mim",
  declined_remote: "recusado pelo outro",
  cancelled_local: "pedido cancelado",
  cancelled_remote: "pedido cancelado pelo outro",
  revoked_local: "revogado por mim",
  revoked_remote: "revogado pelo outro",
};

export function pairingStatusLabel(pairing: Pairing) {
  if (pairing.status === "active" && unreachable(pairing)) return "emparelhado · sem contacto";
  return statusText[pairing.status] ?? pairing.status;
}

/** Sem resposta do outro lado há mais de 2 minutos. */
export function unreachable(pairing: Pairing) {
  if (!pairing.lastError) return false;
  return !pairing.lastContactAt || Date.now() - new Date(pairing.lastContactAt).getTime() > 120000;
}

export function pairingTone(pairing: Pairing) {
  if (pairing.status === "active" && !unreachable(pairing)) return "border-emerald-500/40 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300";
  if (pairing.status === "active" || pairing.status.startsWith("pending")) return "border-amber-500/40 bg-amber-500/10 text-amber-700 dark:text-amber-300";
  return "border-rose-500/40 bg-rose-500/10 text-rose-700 dark:text-rose-300";
}

/** Pedido, aceitação e fim valem só enquanto o emparelhamento está vivo. */
export function isOpenPairing(pairing: Pairing) {
  return pairing.status === "active" || pairing.status === "pending_in" || pairing.status === "pending_out";
}

export function directionText(pairing: Pairing) {
  const name = pairing.peerName || "o outro Bindnet";
  const theyUseMine = pairing.offerEnabled;
  const iUseTheirs = pairing.peerOfferEnabled;
  if (theyUseMine && iUseTheirs) return `bidirecional: ${name} usa os meus serviços e eu uso os dele`;
  if (theyUseMine) return `só saída: ${name} usa os meus serviços`;
  if (iUseTheirs) return `só entrada: eu uso os serviços de ${name}`;
  return "sem serviços partilhados";
}

export function formatExpiry(value?: string) {
  return value ? new Date(value).toLocaleString() : "sem prazo";
}

/** Validades sugeridas (em horas; 0 = sem prazo). */
export const validityOptions: Array<[number, string]> = [
  [1, "1 hora"],
  [24, "1 dia"],
  [24 * 7, "7 dias"],
  [24 * 30, "30 dias"],
  [24 * 365, "1 ano"],
  [0, "sem prazo"],
];

/** Validades da sessão de serviços (0 = enquanto durar o emparelhamento). */
export const offerValidityOptions: Array<[number, string]> = [[0, "Enquanto durar o emparelhamento"], ...validityOptions.filter(([hours]) => hours > 0)];

export function expiryFromHours(hours: number) {
  return hours > 0 ? new Date(Date.now() + hours * 3600000).toISOString() : undefined;
}

function message(error: unknown, fallback: string) {
  return error instanceof ApiError || error instanceof Error ? error.message : fallback;
}

export function usePairings() {
  return useQuery<Pairing[]>({ queryKey: ["mesh", "pairings"], queryFn: () => api.get<Pairing[]>("/mesh/pairings"), refetchInterval: 10000 });
}

export interface ChannelStatus {
  channel: string;
  manual: boolean;
  gateway: boolean;
  working: boolean;
  latencyMs: number;
  error?: string;
}

/** Testa cada canal do emparelhamento (só os ativos); refaz de 30 em 30 s. */
export function useChannelStatus(pairing: Pairing) {
  return useQuery<ChannelStatus[]>({
    queryKey: ["bindnets", "pairing-channels", pairing.id, pairing.channels, pairing.manualChannels],
    queryFn: () => api.get<ChannelStatus[]>(`/mesh/pairings/${pairing.id}/channels/status`),
    enabled: pairing.status === "active",
    refetchInterval: 30000,
  });
}

export function usePairingMutations() {
  const queryClient = useQueryClient();
  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["mesh", "pairings"] });
    queryClient.invalidateQueries({ queryKey: ["bindnets", "mesh"] });
  };
  const request = useMutation({
    mutationFn: (body: PairingTerms & { address: string; channels?: string[] }) => api.post<Pairing>("/mesh/pairings", body, { timeoutMs: 60000 }),
    onSuccess: () => {
      toast.success("Pedido de emparelhamento enviado. O outro Bindnet tem de o aceitar.");
      refresh();
    },
    onError: (error) => toast.error(message(error, "Falha ao enviar o pedido")),
  });
  const accept = useMutation({
    mutationFn: ({ id, terms }: { id: string; terms: PairingTerms }) => api.post<Pairing>(`/mesh/pairings/${id}/accept`, terms, { timeoutMs: 60000 }),
    onSuccess: () => {
      toast.success("Emparelhamento aceite.");
      refresh();
    },
    onError: (error) => toast.error(message(error, "Falha ao aceitar o pedido")),
  });
  const end = useMutation({
    mutationFn: (id: string) => api.post<Pairing>(`/mesh/pairings/${id}/end`, undefined, { timeoutMs: 60000 }),
    onSuccess: (pairing) => {
      toast.success(`Emparelhamento ${statusText[pairing.status] ?? "terminado"}.`);
      refresh();
    },
    onError: (error) => toast.error(message(error, "Falha ao terminar o emparelhamento")),
  });
  const forget = useMutation({
    mutationFn: (id: string) => api.del(`/mesh/pairings/${id}`),
    onSuccess: refresh,
    onError: (error) => toast.error(message(error, "Falha ao remover o registo")),
  });
  const updateOffer = useMutation({
    mutationFn: ({ id, ...offer }: { id: string; services: string[]; reshare: string[]; all?: boolean; offerExpiresAt?: string }) =>
      api.put<Pairing>(`/mesh/pairings/${id}/offer`, offer),
    onSuccess: () => {
      toast.success("Serviços partilhados atualizados. O outro Bindnet vê a mudança na próxima sincronização.");
      refresh();
    },
    onError: (error) => toast.error(message(error, "Falha ao atualizar os serviços partilhados")),
  });
  const addChannel = useMutation({
    mutationFn: ({ id, address }: { id: string; address: string }) => api.post<Pairing>(`/mesh/pairings/${id}/channels`, { address }, { timeoutMs: 60000 }),
    onSuccess: () => {
      toast.success("Canal confirmado e guardado: chega ao Bindnet emparelhado.");
      refresh();
    },
    onError: (error) => toast.error(message(error, "Falha ao reforçar o canal")),
  });
  const removeChannel = useMutation({
    mutationFn: ({ id, address }: { id: string; address: string }) => api.del<Pairing>(`/mesh/pairings/${id}/channels?address=${encodeURIComponent(address)}`),
    onSuccess: refresh,
    onError: (error) => toast.error(message(error, "Falha ao remover o canal")),
  });
  return { request, accept, end, forget, updateOffer, addChannel, removeChannel };
}
