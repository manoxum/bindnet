import { ExternalLink } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { buttonVariants } from "@/components/ui/button";
import { EmptyState } from "@/components/bindnets/EmptyState";
import type { serviceRowsForNode } from "@/lib/mesh";

interface BindnetServicesTabProps {
  services: ReturnType<typeof serviceRowsForNode>;
}

// serviceUrl devolve o endereço a abrir no browser; nomes curinga ou que não
// são hostnames (ex.: *.zona) não têm um endereço único.
function serviceUrl(name: string) {
  const host = name.trim().replace(/\.$/, "");
  if (!/^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$/i.test(host)) return null;
  return `https://${host}/`;
}

export function BindnetServicesTab({ services }: BindnetServicesTabProps) {
  if (services.length === 0) {
    return <EmptyState label="Nenhum serviço anunciado por este nó." />;
  }

  return (
    <div className="divide-y rounded-md border">
      {services.map((service) => {
        const url = serviceUrl(service.name);
        return (
          <div
            key={`${service.name}:${service.via}`}
            className="grid gap-3 p-3 sm:grid-cols-[1fr_auto_auto_auto] sm:items-center"
          >
            <div className="min-w-0">
              {url ? (
                <a
                  href={url}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="block truncate font-medium hover:underline"
                  title={`Abrir ${service.name} numa nova aba`}
                >
                  {service.name}
                </a>
              ) : (
                <p className="truncate font-medium">{service.name}</p>
              )}
              <p className="truncate text-xs text-muted-foreground">{service.via}</p>
            </div>
            <span className="text-sm text-muted-foreground">{service.detail}</span>
            <Badge variant={service.state === "ok" || service.state === "local" ? "success" : "secondary"}>
              {service.state}
            </Badge>
            {url ? (
              <a
                href={url}
                target="_blank"
                rel="noopener noreferrer"
                className={buttonVariants({ variant: "outline", size: "sm" })}
              >
                <ExternalLink className="h-4 w-4" />
                Abrir
              </a>
            ) : (
              <span />
            )}
          </div>
        );
      })}
    </div>
  );
}
