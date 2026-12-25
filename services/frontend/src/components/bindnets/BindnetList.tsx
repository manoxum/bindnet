import { useState } from "react";
import { ViewToggle, type ViewMode } from "@/components/ui/view-toggle";
import { AddBindnetActions } from "@/components/bindnets/AddBindnetActions";
import { BindnetCard } from "@/components/bindnets/BindnetCard";
import { BindnetSection } from "@/components/bindnets/BindnetSection";
import { BindnetTable } from "@/components/bindnets/BindnetTable";
import { EmptyState } from "@/components/bindnets/EmptyState";
import { MobileActions } from "@/components/bindnets/MobileActions";
import { PhoneCard } from "@/components/bindnets/PhoneCard";
import type { BindnetNode, MeshData } from "@/lib/mesh";

interface BindnetListProps {
  data?: MeshData;
  onUnlink: (node: BindnetNode) => void;
}

const grid = "grid gap-4 grid-cols-[repeat(auto-fill,minmax(min(100%,20rem),1fr))]";

// Os outros nós da malha, separados pelo que são: servidores e celulares.
export function BindnetList({ data, onUnlink }: BindnetListProps) {
  const [view, setView] = useState<ViewMode>("grid");
  const others = (data?.nodes ?? []).filter((node) => node.kind !== "local");
  const servers = others.filter((node) => !node.pairing?.mobile);
  const phones = others.filter((node) => node.pairing?.mobile);
  const loading = <div className="h-36 animate-pulse rounded-lg border bg-muted/30" />;

  return (
    <>
      <BindnetSection
        title="Servidores"
        description="Outros Bindnets com quem este troca serviços."
        count={servers.length}
        actions={
          <>
            {servers.length > 0 && <ViewToggle value={view} onChange={setView} />}
            <AddBindnetActions pairings={data?.pairings} />
          </>
        }
      >
        {!data ? (
          loading
        ) : servers.length === 0 ? (
          <EmptyState label="Ainda não há outros servidores. Procure na rede ou emparelhe pelo endereço." />
        ) : view === "grid" ? (
          <div className={grid}>
            {servers.map((node) => (
              <BindnetCard key={node.id} node={node} data={data} onUnlink={onUnlink} />
            ))}
          </div>
        ) : (
          <BindnetTable nodes={servers} data={data} emptyMessage="Nenhum servidor encontrado." onUnlink={onUnlink} />
        )}
      </BindnetSection>

      <BindnetSection
        title="Celulares"
        description="Usam os serviços deste computador em qualquer rede, pelo app Android."
        count={phones.length}
        actions={<MobileActions />}
      >
        {!data ? (
          loading
        ) : phones.length === 0 ? (
          <EmptyState label="Nenhum celular emparelhado. Instale o app e use «Procurar celular» ou leia o QR em «Parear celular»." />
        ) : (
          <div className={grid}>
            {phones.map((node) => node.pairing && <PhoneCard key={node.id} node={node} pairing={node.pairing} onUnlink={onUnlink} />)}
          </div>
        )}
      </BindnetSection>
    </>
  );
}
