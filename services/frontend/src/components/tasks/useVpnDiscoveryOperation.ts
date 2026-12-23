import { useEffect } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useVpnDiscovery, VPN_KEYS } from "@/components/vpn/useVpn";

const STEP_LABELS: Record<string, string> = { vpngate: "VPN Gate", vpnbook: "VPNBook", riseup: "RiseupVPN", coopvpn: "CoopVPN (beta)" };

// Ponte entre a descoberta (que corre no vpn-egress) e o painel de operações:
// traduz o estado do servidor para o evento «long-operation» que o painel ouve,
// como no kaxafirme-deploy. Como o estado vem do servidor, sobrevive a mudar de
// página e a recarregar. Montar uma vez, dentro do AppLayout.
export function useVpnDiscoveryOperation() {
  const queryClient = useQueryClient();
  const { data: job } = useVpnDiscovery();

  useEffect(() => {
    if (!job || job.state === "idle") return;
    const status = job.state === "running" ? "running" : job.state === "done" ? "success" : "error";
    const steps = job.steps;
    const finished = steps.filter((step) => step.state !== "running").length;
    const logs = steps.map((step) =>
      `${STEP_LABELS[step.id] ?? step.id}: ${step.state === "running" ? "a procurar…" : step.state === "done" ? `${step.count} servidor(es)` : `falhou (${step.error ?? "erro"})`}`,
    );
    window.dispatchEvent(
      new CustomEvent("long-operation", {
        detail: {
          operationId: `vpn-discovery:${job.startedAt}`,
          label: "Procurar servidores VPN",
          status,
          progress: status === "running" ? (steps.length ? Math.round((finished / steps.length) * 100) : 0) : 100,
          detail: status === "success" ? `${job.servers} servidor(es) no catálogo` : status === "running" ? "A consultar os provedores públicos" : undefined,
          error: job.error,
          logs,
          phase: status === "running" ? "transferring" : "done",
        },
      }),
    );
    if (status !== "running") queryClient.invalidateQueries({ queryKey: VPN_KEYS.overview });
  }, [job, queryClient]);

  // Os testes dos servidores correm no vpn-egress depois da descoberta (ou do «Repetir»): mostram-se como
  // uma operação própria e, a cada passo, refrescam a lista para os estados aparecerem à medida que chegam.
  const tests = job?.tests;
  useEffect(() => {
    if (!tests || tests.batch === 0) return;
    const finished = !tests.running;
    window.dispatchEvent(
      new CustomEvent("long-operation", {
        detail: {
          operationId: `vpn-tests:${tests.batch}`,
          label: "Testar servidores VPN",
          status: finished ? "success" : "running",
          progress: tests.total ? Math.round((tests.done / tests.total) * 100) : finished ? 100 : 0,
          detail: `${tests.done} de ${tests.total} servidor(es) testado(s)`,
          phase: finished ? "done" : "transferring",
        },
      }),
    );
    queryClient.invalidateQueries({ queryKey: VPN_KEYS.overview });
  }, [tests?.batch, tests?.done, tests?.running, tests?.total, queryClient]);
}
