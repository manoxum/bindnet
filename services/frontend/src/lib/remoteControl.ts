// Controle remoto (/api/remote-control): acordo com cada nó emparelhado, borda
// do ecrã e o que o programa de computador está a ver (SoT/remote-control.md).
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api } from "@/lib/api";

/** Sentido visto deste computador: send = eu controlo, receive = controla-me. */
export type ControlMode = "send" | "receive" | "both";
export type ControlState = "none" | "planned" | "pending_out" | "pending_in" | "active" | "declined" | "ended";
export type Side = "left" | "right" | "top" | "bottom";
/** "" = ainda sem borda. */
export type Edge = Side | "";

export interface ControlTerms {
  mode: ControlMode;
  /** 0 = enquanto durar o emparelhamento. */
  minutes: number;
  screen: boolean;
}

/** O que quem controla muda quando quiser; o PUT leva sempre tudo. */
export interface ControlLayout {
  enabled: boolean;
  side: Edge;
  position: number;
  clipboard: boolean;
  adbSerial: string;
}

export interface ControlNode extends ControlTerms, ControlLayout {
  id: string;
  name: string;
  mobile: boolean;
  state: ControlState;
  expiresAt?: string;
  /** Este nó tem senha para controlar este computador; com ela também vê o ecrã. */
  password: boolean;
  passwordScreen: boolean;
}

export interface AgentLink {
  name?: string;
  kind?: "network" | "bluetooth" | "usb";
  latencyMs?: number;
  use?: "control" | "files" | "idle";
}

export interface AgentNodeStatus {
  connected?: boolean;
  controlling?: boolean;
  controlled?: boolean;
  width?: number;
  height?: number;
  problem?: string;
  links?: AgentLink[] | null;
}

export interface AgentStatus {
  host?: string;
  os?: string;
  width?: number;
  height?: number;
  problem?: string;
  adbDevices?: Array<{ serial: string; model?: string }> | null;
  nodes?: Record<string, AgentNodeStatus> | null;
}

export interface RemoteControl {
  nodes: ControlNode[];
  /** null = o programa de computador não está aberto. */
  agent: AgentStatus | null;
}

export interface LayoutChange {
  id: string;
  layout: ControlLayout;
}

const queryKey = ["remote-control"];
const layoutKey = ["remote-control", "layout"];
const nodePath = (id: string) => `/remote-control/nodes/${encodeURIComponent(id)}`;
// Pedir e aceitar falam com o outro nó antes de responder.
const peerTimeout = { timeoutMs: 60000 };

export const controls = (node: ControlNode) => node.state === "active" && node.mode !== "receive";
export const canRequest = (node: ControlNode) => ["none", "declined", "ended"].includes(node.state);

export function layoutOf({ enabled, side, position, clipboard, adbSerial }: ControlLayout): ControlLayout {
  return { enabled, side, position, clipboard, adbSerial };
}

export function useRemoteControl() {
  const queryClient = useQueryClient();
  return useQuery<RemoteControl>({
    queryKey,
    queryFn: async () => {
      const { nodes, agent } = await api.get<RemoteControl>("/remote-control");
      return { agent, nodes: nodes.map((node) => ({ ...node, name: node.name || (node.mobile ? "Celular" : "Bindnet sem nome") })) };
    },
    // Uma leitura a meio da gravação traria de volta a posição antiga.
    refetchInterval: () => (queryClient.isMutating({ mutationKey: layoutKey }) ? false : 2000),
  });
}

const requested: Partial<Record<ControlState, string>> = {
  planned: "Controle remoto pedido: segue quando o emparelhamento for aceite.",
  pending_out: "Pedido de controle enviado. O outro computador tem de o aceitar.",
  active: "Controle remoto ativo.",
};

function failed(title: string) {
  return (error: Error) => toast.error(title, { description: error.message });
}

export function useRemoteControlMutations() {
  const queryClient = useQueryClient();
  const refresh = () => void queryClient.invalidateQueries({ queryKey });

  const request = useMutation({
    mutationFn: ({ id, terms, password }: { id: string; terms: ControlTerms; password?: string }) =>
      api.post<ControlNode>(`${nodePath(id)}/request`, { ...terms, password }, peerTimeout),
    onSuccess: (node) => toast.success(requested[node.state] ?? "Controle remoto pedido."),
    onError: failed("Controle remoto não pedido"),
    onSettled: refresh,
  });
  const accept = useMutation({
    mutationFn: ({ id, terms }: { id: string; terms: ControlTerms }) => api.post<ControlNode>(`${nodePath(id)}/accept`, terms, peerTimeout),
    onSuccess: () => toast.success("Controle remoto aceite."),
    onError: failed("Falha ao aceitar o controle"),
    onSettled: refresh,
  });
  const end = useMutation({
    mutationFn: ({ id }: { id: string; done: string }) => api.post<ControlNode>(`${nodePath(id)}/end`),
    onSuccess: (_, { done }) => toast.success(done),
    onError: failed("Falha ao encerrar o controle"),
    onSettled: refresh,
  });
  const view = useMutation({
    mutationFn: (id: string) => api.post<ControlNode>(`${nodePath(id)}/view`),
    onSuccess: (node) => toast.success(`O ecrã de ${node.name || "outro nó"} abre no programa Bindnet deste computador.`),
    onError: failed("Falha ao abrir o ecrã"),
  });
  const saveLayouts = useMutation({
    mutationKey: layoutKey,
    scope: { id: "remote-control-layout" },
    mutationFn: async (changes: LayoutChange[]) => {
      for (const { id, layout } of changes) await api.put<ControlNode>(nodePath(id), layout);
    },
    onMutate: async (changes) => {
      await queryClient.cancelQueries({ queryKey });
      queryClient.setQueryData<RemoteControl>(queryKey, (current) =>
        current && {
          ...current,
          nodes: current.nodes.map((node) => ({ ...node, ...changes.find((change) => change.id === node.id)?.layout })),
        },
      );
    },
    onError: failed("Falha ao guardar"),
    // Só a última gravação relê: antes disso o servidor ainda não tem as outras.
    onSettled: () => {
      if (queryClient.isMutating({ mutationKey: layoutKey }) === 1) refresh();
    },
  });
  return { request, accept, end, view, saveLayouts };
}
