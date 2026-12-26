import { useState } from "react";
import { Link } from "react-router-dom";
import { Plus } from "lucide-react";
import { Button, buttonVariants } from "@/components/ui/button";
import { BindnetSection } from "@/components/bindnets/BindnetSection";
import { EmptyState } from "@/components/bindnets/EmptyState";
import { AccessPasswords } from "@/components/displays/AccessPasswords";
import { AgentNotice } from "@/components/displays/AgentNotice";
import { ArrangementCanvas } from "@/components/displays/ArrangementCanvas";
import { ControlledNodeCard } from "@/components/displays/ControlledNodeCard";
import { ControllersList } from "@/components/displays/ControllersList";
import { ControlRequests } from "@/components/displays/ControlRequests";
import { RequestControlDialog } from "@/components/displays/RequestControlDialog";
import { usePageHeader } from "@/hooks/usePageHeader";
import { layoutChanges, nodesOn, placeNode, type Spot } from "@/lib/displayLayout";
import { canRequest, controls, useRemoteControl, useRemoteControlMutations } from "@/lib/remoteControl";

export function DisplaysPage() {
  usePageHeader({ title: "Ecrãs", description: "Um só rato e teclado para este computador e os que estão à volta dele." });
  const [adding, setAdding] = useState(false);
  const control = useRemoteControl();
  const { saveLayouts } = useRemoteControlMutations();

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

  const controlled = nodes.filter(controls);
  const controllers = nodes.filter((node) => node.state === "active" && node.mode === "receive");
  const place = (id: string, spot: Spot) => {
    const changes = layoutChanges(controlled, placeNode(controlled, id, spot));
    if (changes.length > 0) saveLayouts.mutate(changes);
  };

  return (
    <div className="space-y-8">
      <AgentNotice agent={agent} />
      <ControlRequests nodes={nodes} />
      <BindnetSection
        title="Ecrãs que controlo"
        description="Arraste cada ecrã para a borda por onde o cursor deve passar."
        count={controlled.length}
        actions={
          <Button size="sm" onClick={() => setAdding(true)}>
            <Plus className="h-4 w-4" />
            Adicionar controle
          </Button>
        }
      >
        {controlled.length === 0 ? (
          <EmptyState label="Ainda não controla nenhum ecrã. Use «Adicionar controle» para pedir." />
        ) : (
          // Em ecrãs largos o arranjo fica ao lado dos cartões, para nada ficar abaixo da dobra.
          <div className="grid items-start gap-4 xl:grid-cols-[minmax(0,1fr)_23rem]">
            <div className="xl:sticky xl:top-0">
              <ArrangementCanvas nodes={controlled} agent={agent} onPlace={place} />
            </div>
            <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,21rem),1fr))] gap-4">
              {controlled.map((node) => (
                <ControlledNodeCard
                  key={node.id}
                  node={node}
                  agent={agent}
                  onEdge={(edge) => place(node.id, { edge, index: nodesOn(controlled, edge).length })}
                />
              ))}
            </div>
          </div>
        )}
      </BindnetSection>
      {controllers.length > 0 && (
        <BindnetSection
          title="Controlam este computador"
          description="Usam o rato e o teclado daqui sem voltar a perguntar, enquanto o acordo valer."
          count={controllers.length}
          actions={null}
        >
          <ControllersList nodes={controllers} agent={agent} />
        </BindnetSection>
      )}
      <BindnetSection
        title="Senhas de acesso"
        description="Cada nó com a sua senha: quem a souber controla este computador sem pedir autorização."
        count={nodes.filter((node) => node.password).length}
        actions={null}
      >
        <AccessPasswords nodes={nodes} />
      </BindnetSection>
      {adding && <RequestControlDialog candidates={nodes.filter(canRequest)} onClose={() => setAdding(false)} />}
    </div>
  );
}
