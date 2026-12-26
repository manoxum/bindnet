import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { SnxTab } from "@/components/vpn/SnxTab";
import { VpnDevicesCard } from "@/components/vpn/VpnDevicesCard";
import { VpnDynamicProfilesCard } from "@/components/vpn/VpnDynamicProfilesCard";
import { VpnHotspotCard } from "@/components/vpn/VpnHotspotCard";
import { VpnProfilesCard } from "@/components/vpn/VpnProfilesCard";
import { VpnSourcesCard } from "@/components/vpn/VpnSourcesCard";
import { VpnTunnelsCard } from "@/components/vpn/VpnTunnelsCard";
import { useVpnOverview } from "@/components/vpn/useVpn";
import { useUrlTab } from "@/hooks/useUrlTab";
import { usePageHeader } from "@/hooks/usePageHeader";

export function VpnPage() {
  usePageHeader({
    title: "VPN",
    description: "Saída por túneis OpenVPN para os dispositivos do hotspot: perfis, servidores públicos e política por dispositivo.",
  });
  const [tab, setTab] = useUrlTab("hotspot");
  const overview = useVpnOverview();

  return (
    <Tabs value={tab} onValueChange={setTab} className="space-y-6">
      <TabsList className="h-auto flex-wrap justify-start">
        <TabsTrigger value="hotspot">Hotspot</TabsTrigger>
        <TabsTrigger value="tunnels">Túneis</TabsTrigger>
        <TabsTrigger value="profiles">Perfis</TabsTrigger>
        <TabsTrigger value="sources">Fontes</TabsTrigger>
        <TabsTrigger value="snx">Rede interna (SNX)</TabsTrigger>
      </TabsList>
      {overview.isError && tab !== "snx" && (
        <p className="text-sm text-destructive">O serviço vpn-egress não responde. Verifique o contentor.</p>
      )}
      <TabsContent value="hotspot" className="space-y-6">
        <VpnHotspotCard overview={overview.data} />
        <VpnDevicesCard />
      </TabsContent>
      <TabsContent value="tunnels"><VpnTunnelsCard overview={overview.data} /></TabsContent>
      <TabsContent value="profiles" className="space-y-6">
        <VpnDynamicProfilesCard overview={overview.data} />
        <VpnProfilesCard overview={overview.data} />
      </TabsContent>
      <TabsContent value="sources"><VpnSourcesCard overview={overview.data} /></TabsContent>
      <TabsContent value="snx"><SnxTab /></TabsContent>
    </Tabs>
  );
}
