import { useNavigate, useParams } from "react-router-dom";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { ArrowLeft, Cable, Globe2, LayoutGrid, Route, ShieldCheck, Terminal } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { api, ApiError } from "@/lib/api";
import {
  allAddresses,
  metricCards,
  neighborRows,
  remoteRoutes,
  routesViaNode,
  serviceRowsForNode,
  useMeshData,
} from "@/lib/mesh";
import { EmptyState } from "@/components/bindnets/EmptyState";
import { BindnetCaSection } from "@/components/bindnets/BindnetCaSection";
import { BindnetOverviewTab } from "@/components/bindnets/BindnetOverviewTab";
import { MobileVpnCard } from "@/components/bindnets/MobileVpnCard";
import { RemoteControlCard } from "@/components/bindnets/RemoteControlCard";
import { PairingDetailsCard } from "@/components/bindnets/PairingDetailsCard";
import { PairingServicesPanel } from "@/components/bindnets/PairingServicesPanel";
import { BindnetServicesTab } from "@/components/bindnets/BindnetServicesTab";
import { BindnetSshTab } from "@/components/bindnets/BindnetSshTab";
import { LocalServicesTab } from "@/components/bindnets/LocalServicesTab";
import { BindnetNeighborsTab } from "@/components/bindnets/BindnetNeighborsTab";
import { BindnetRoutesTab } from "@/components/bindnets/BindnetRoutesTab";
import { usePageHeader } from "@/hooks/usePageHeader";
import { useUrlTab } from "@/hooks/useUrlTab";

export function BindnetDetailPage() {
  const { nodeId } = useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [tab, setTab] = useUrlTab("overview");
  const mesh = useMeshData();
  const id = nodeId ? decodeURIComponent(nodeId) : "";
  const data = mesh.data;
  const node = data?.nodes.find((candidate) => candidate.id === id);

  usePageHeader({ title: node?.name ?? "Servidores Bindnet", description: node ? allAddresses(node).join(", ") : undefined });

  const forgetRoute = useMutation({
    mutationFn: (domain: string) => api.del(`/dns/routes/${domain}`),
    onSuccess: () => {
      toast.success("Rota removida.");
      queryClient.invalidateQueries({ queryKey: ["bindnets", "mesh"] });
    },
    onError: (error) => toast.error(error instanceof ApiError ? error.message : "Falha ao remover rota"),
  });

  if (!mesh.isLoading && !node) {
    return (
      <div className="space-y-4">
        <Button variant="ghost" onClick={() => navigate("/bindnets")}>
          <ArrowLeft className="h-4 w-4" />
          Voltar
        </Button>
        <EmptyState label="Servidor Bindnet não encontrado." />
      </div>
    );
  }

  if (!data || !node) {
    return <div className="h-80 animate-pulse rounded-lg border bg-muted/30" />;
  }

  const services = serviceRowsForNode(node, data);
  const neighbors = neighborRows(node, data);
  const routed = routesViaNode(node, data.routes);
  const visibleRoutes = node.kind === "direct" ? routed : remoteRoutes(data);
  const metrics = metricCards(node, data);

  return (
    <div className="space-y-6">
      <Tabs value={tab} onValueChange={setTab}>
        <TabsList>
          <TabsTrigger value="overview">
            <LayoutGrid className="h-4 w-4" />
            Overview
          </TabsTrigger>
          <TabsTrigger value="services">
            <Globe2 className="h-4 w-4" />
            Serviços ({services.length})
          </TabsTrigger>
          <TabsTrigger value="neighbors">
            <Cable className="h-4 w-4" />
            Vizinhos ({neighbors.length})
          </TabsTrigger>
          <TabsTrigger value="routes">
            <Route className="h-4 w-4" />
            Rotas ({visibleRoutes.length})
          </TabsTrigger>
          <TabsTrigger value="ca">
            <ShieldCheck className="h-4 w-4" />
            Certificado
          </TabsTrigger>
          {node.pairing?.status === "active" && !node.pairing.mobile && (
            <TabsTrigger value="ssh">
              <Terminal className="h-4 w-4" />
              SSH
            </TabsTrigger>
          )}
        </TabsList>
        {node.pairing?.status === "active" && !node.pairing.mobile && (
          <TabsContent value="ssh">
            <BindnetSshTab pairing={node.pairing} />
          </TabsContent>
        )}
        <TabsContent value="overview">
          <div className="space-y-4">
            {node.pairing && <PairingDetailsCard pairing={node.pairing} />}
            {node.pairing?.status === "active" && <RemoteControlCard pairingId={node.pairing.id} kind="display" />}
            {node.pairing?.status === "active" && <RemoteControlCard pairingId={node.pairing.id} />}
            {node.pairing?.mobile && node.pairing.status === "active" && <MobileVpnCard pairing={node.pairing} />}
            <BindnetOverviewTab node={node} metrics={metrics} routes={data?.routes} />
          </div>
        </TabsContent>
        <TabsContent value="services">
          {node.kind === "local" ? (
            <LocalServicesTab services={data?.localServices ?? []} />
          ) : (
            <>
              {node.pairing?.status === "active" && <PairingServicesPanel pairing={node.pairing} />}
              <BindnetServicesTab services={services} />
            </>
          )}
        </TabsContent>
        <TabsContent value="neighbors">
          <BindnetNeighborsTab neighbors={neighbors} />
        </TabsContent>
        <TabsContent value="routes">
          <BindnetRoutesTab
            routes={visibleRoutes}
            forgetPending={forgetRoute.isPending}
            onForget={(domain) => forgetRoute.mutate(domain)}
          />
        </TabsContent>
        <TabsContent value="ca">
          <BindnetCaSection node={node} />
        </TabsContent>
      </Tabs>
    </div>
  );
}
