import { Link } from "react-router-dom";
import { buttonVariants } from "@/components/ui/button";
import { BindnetSection } from "@/components/bindnets/BindnetSection";
import { EmptyState } from "@/components/bindnets/EmptyState";
import { AccessPasswords } from "@/components/displays/AccessPasswords";
import { AgentNotice } from "@/components/displays/AgentNotice";
import { ControllersList } from "@/components/displays/ControllersList";
import { ControlRequests } from "@/components/displays/ControlRequests";
import { ScreenArrangement } from "@/components/displays/grid/ScreenArrangement";
import { usePageHeader } from "@/hooks/usePageHeader";
import { useRemoteControl } from "@/lib/remoteControl";

export function DisplaysPage() {
  usePageHeader({ title: "Ecrãs", description: "Um só rato e teclado para este computador e os que estão à volta dele." });
  const control = useRemoteControl();
  const display = useRemoteControl("display");

  if (!control.data) {
    if (control.isError) return <EmptyState label={`Não foi possível ler o controle remoto: ${control.error.message}`} />;
    return (
      <div role="status" className="h-80 animate-pulse rounded-lg border bg-muted/30">
        <span className="sr-only">A carregar os ecrãs...</span>
      </div>
    );
  }
  const { nodes, agent } = control.data;
  if (nodes.length === 0) {
    return (
      <div className="space-y-4 text-center">
        <EmptyState label="Nenhum computador ou celular emparelhado. O controle remoto começa por um emparelhamento." />
        <Link to="/bindnets" className={buttonVariants()}>
          Emparelhar em Bindnets
        </Link>
      </div>
    );
  }

  const displays = display.data?.nodes ?? [];
  const receiving = (["control", "display"] as const).flatMap((kind) =>
    (kind === "control" ? nodes : displays).filter((node) => node.state === "active" && node.mode === "receive").map((node) => ({ kind, node })),
  );

  return (
    <div className="space-y-8">
      <AgentNotice agent={agent} />
      <ControlRequests nodes={nodes} />
      <ControlRequests nodes={displays} kind="display" />
      {display.isError && <EmptyState label={`Não foi possível ler os ecrãs externos: ${display.error.message}`} />}
      <ScreenArrangement
        sessions={{ control: nodes, display: displays }}
        agent={agent}
        home={{ monitors: agent?.screens ?? [], cells: control.data.screens ?? {} }}
      />
      {receiving.length > 0 && (
        <BindnetSection title="Usam este computador" description="Sem voltar a perguntar, enquanto o acordo valer." count={receiving.length} actions={null}>
          <ControllersList sessions={receiving} agent={agent} />
        </BindnetSection>
      )}
      <BindnetSection
        title="Senhas de acesso"
        description="Crie senhas e ligue-as aos nós: quem as souber controla este computador sem pedir autorização."
        count={nodes.filter((node) => node.password).length}
        actions={null}
      >
        <AccessPasswords nodes={nodes} />
      </BindnetSection>
    </div>
  );
}
