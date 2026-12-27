// Sessões por nó: controle remoto (/api/remote-control) e ecrã externo
// (/api/external-display), com o mesmo ciclo de pedido e aceitação; mais a
// borda do ecrã e o que o programa de computador está a ver (SoT/remote-control.md).
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api } from "@/lib/api";
import type { ControlLayout, ControlNode, ControlState, ControlTerms, LayoutChange, RemoteControl, SessionKind } from "@/lib/displays/types";

export type * from "@/lib/displays/types";

const layoutKey = ["remote-control", "layout"];
const apiPaths: Record<SessionKind, string> = { control: "/remote-control", display: "/external-display" };
const queryKeys: Record<SessionKind, string[]> = { control: ["remote-control"], display: ["external-display"] };
export const sessionNames: Record<SessionKind, string> = { control: "controle remoto", display: "ecrã externo" };
// Pedir e aceitar falam com o outro nó antes de responder.
const peerTimeout = { timeoutMs: 60000 };

export const controls = (node: ControlNode) => node.state === "active" && node.mode !== "receive";
export const canRequest = (node: ControlNode) => ["none", "declined", "ended"].includes(node.state);

export function layoutOf({ enabled, side, position, x, y, clipboard, adbSerial, pointerSpeed, screens }: ControlLayout): ControlLayout {
  return { enabled, side, position, x, y, clipboard, adbSerial, pointerSpeed, screens: screens ?? {} };
}

export function useRemoteControl(kind: SessionKind = "control") {
  const queryClient = useQueryClient();
  return useQuery<RemoteControl>({
    queryKey: queryKeys[kind],
    queryFn: async () => {
      const { nodes, agent, screens } = await api.get<RemoteControl>(apiPaths[kind]);
      return { agent, screens, nodes: nodes.map((node) => ({ ...node, name: node.name || (node.mobile ? "Celular" : "Bindnet sem nome") })) };
    },
    // Uma leitura a meio da gravação traria de volta a posição antiga.
    refetchInterval: () => (queryClient.isMutating({ mutationKey: layoutKey }) ? false : 2000),
  });
}

const requestedText: Partial<Record<ControlState, string>> = {
  planned: "Sessão pedida: segue quando o emparelhamento for aceite.",
  pending_out: "Pedido enviado. O outro computador tem de o aceitar.",
  active: "Sessão ativa.",
};

function failed(title: string) {
  return (error: Error) => toast.error(title, { description: error.message });
}

export function useRemoteControlMutations(kind: SessionKind = "control") {
  const queryClient = useQueryClient();
  const queryKey = queryKeys[kind];
  const name = sessionNames[kind];
  const nodePath = (id: string) => `${apiPaths[kind]}/nodes/${encodeURIComponent(id)}`;
  const refresh = () => void queryClient.invalidateQueries({ queryKey });

  const request = useMutation({
    mutationFn: ({ id, terms, password }: { id: string; terms: ControlTerms; password?: string }) =>
      api.post<ControlNode>(`${nodePath(id)}/request`, { ...terms, password }, peerTimeout),
    onSuccess: (node) => toast.success(requestedText[node.state] ?? "Sessão pedida."),
    onError: failed(`Pedido de ${name} não enviado`),
    onSettled: refresh,
  });
  const accept = useMutation({
    mutationFn: ({ id, terms }: { id: string; terms: ControlTerms }) => api.post<ControlNode>(`${nodePath(id)}/accept`, terms, peerTimeout),
    onSuccess: () => toast.success("Pedido aceite."),
    onError: failed(`Falha ao aceitar o ${name}`),
    onSettled: refresh,
  });
  const end = useMutation({
    mutationFn: ({ id }: { id: string; done: string }) => api.post<ControlNode>(`${nodePath(id)}/end`),
    onSuccess: (_, { done }) => toast.success(done),
    onError: failed(`Falha ao encerrar o ${name}`),
    onSettled: refresh,
  });
  // Controle: abre o ecrã do outro aqui. Ecrã externo: abre o monitor extra nele.
  const view = useMutation({
    mutationFn: (id: string) => api.post<ControlNode>(`${nodePath(id)}/view`),
    onSuccess: (node) =>
      toast.success(
        kind === "control"
          ? `O ecrã de ${node.name || "outro nó"} abre no programa Bindnet deste computador.`
          : `O programa Bindnet deste computador abre o monitor extra em ${node.name || "outro nó"}.`,
      ),
    onError: failed(kind === "control" ? "Falha ao abrir o ecrã" : "Falha ao projetar"),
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
