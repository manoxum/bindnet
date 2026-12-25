import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import { Wifi, Globe, Server, Database } from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { buttonVariants } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { api } from "@/lib/api";
import { usePageHeader } from "@/hooks/usePageHeader";

interface ServiceStatus {
  key: string;
  running: boolean;
  status: string;
  startedAt?: string;
}

const serviceInfo: Record<string, { title: string; icon: typeof Wifi; link?: string; linkLabel?: string }> = {
  hotspot: { title: "Hotspot Wi-Fi", icon: Wifi },
  dns: { title: "DNS split-horizon", icon: Globe },
  nginx: { title: "Nginx de borda", icon: Server, link: "/nginx", linkLabel: "Gerir sites" },
  postgres: { title: "Postgres", icon: Database },
};

export function DashboardPage() {
  usePageHeader({ title: "Visão geral", description: "Status dos serviços do stack bindnet." });

  const { data, isLoading } = useQuery<ServiceStatus[]>({
    queryKey: ["dashboard"],
    queryFn: () => api.get<ServiceStatus[]>("/dashboard"),
    refetchInterval: 5000,
  });

  const hotspotConfig = useQuery<Record<string, string>>({
    queryKey: ["hotspot", "config"],
    queryFn: () => api.get<Record<string, string>>("/hotspot/config"),
  });
  const hotspotNeedsSetup = !!hotspotConfig.data && (!hotspotConfig.data.WIFI_SSID || !hotspotConfig.data.WIFI_INTERFACE);

  return (
    <div className="space-y-6">
      {hotspotNeedsSetup && (
        <Card className="border-primary/40">
          <CardHeader className="flex flex-row items-center gap-2 space-y-0 pb-2">
            <Wifi className="h-4 w-4 text-primary" />
            <CardTitle>Hotspot ainda não configurado</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="mb-3 max-w-3xl text-sm text-muted-foreground">
              Defina o SSID, a senha e a interface Wi-Fi antes de ligar o hotspot. Este card some sozinho assim que a
              configuração for concluída.
            </p>
            <Link to="/hotspot" className={buttonVariants({ size: "sm" })}>
              Configurar hotspot
            </Link>
          </CardContent>
        </Card>
      )}

      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 2xl:grid-cols-4">
        {(data ?? Object.keys(serviceInfo).map((key) => ({ key, running: false, status: "" }))).map((service) => {
          const info = serviceInfo[service.key];
          if (!info) return null;
          const Icon = info.icon;
          return (
            <Card key={service.key}>
              <CardHeader className="flex flex-row items-center gap-3 space-y-0 p-4 pb-3">
                <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground">
                  <Icon className="h-4 w-4" />
                </div>
                <CardTitle className="truncate text-sm">{info.title}</CardTitle>
              </CardHeader>
              <CardContent className="flex min-h-9 items-center justify-between gap-2 p-4 pt-0">
                {isLoading ? (
                  <span className="text-sm text-muted-foreground">Carregando...</span>
                ) : (
                  <Badge variant={service.running ? "success" : "secondary"}>
                    {service.running ? "rodando" : service.status || "parado"}
                  </Badge>
                )}
                {info.link && (
                  <Link to={info.link} className="-my-2 py-2 text-right text-sm text-muted-foreground hover:text-foreground hover:underline">
                    {info.linkLabel}
                  </Link>
                )}
              </CardContent>
            </Card>
          );
        })}
      </div>
    </div>
  );
}
