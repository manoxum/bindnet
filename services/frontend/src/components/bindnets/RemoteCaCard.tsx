import { useState } from "react";
import { Download } from "lucide-react";
import { buttonVariants } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { InstallCaCard, type InstallLocalCAResult } from "@/components/InstallCaCard";
import { api } from "@/lib/api";
import { type BindnetNode, allAddresses, isGatewayAddress, peerHost } from "@/lib/mesh";

const defaultPanelPort = "8090";

// remoteCaUrl aponta para o backend deste nó, que busca a CA pública do
// Bindnet remoto: o painel corre em HTTPS e o browser bloqueia o pedido
// direto a http://<ip-do-peer>:8090 (conteúdo misto). O endereço é público
// (como /api/mesh/ca), por isso serve também aos comandos de instalação.
function remoteCaUrl(node: BindnetNode, port: string) {
  const params = new URLSearchParams();
  for (const address of allAddresses(node)) params.append("address", isGatewayAddress(address) ? address : peerHost(address));
  if (port.trim() && port.trim() !== defaultPanelPort) params.set("port", port.trim());
  return `${window.location.origin}/api/mesh/peers/ca?${params.toString()}`;
}

async function fetchRemoteCa(url: string) {
  const response = await fetch(url);
  const body = await response.text();
  if (!response.ok) throw new Error(body.trim() || `Servidor respondeu ${response.status}`);
  return body;
}

export function RemoteCaCard({ node }: { node: BindnetNode }) {
  const [port, setPort] = useState(defaultPanelPort);
  const caUrl = remoteCaUrl(node, port);

  const installLocal = async () => {
    const certificatePem = await fetchRemoteCa(caUrl);
    return api.post<InstallLocalCAResult>("/certificates/ca/install-local", { certificatePem });
  };

  return (
    <div className="grid gap-4 lg:grid-cols-2">
      <Card>
        <CardHeader>
          <CardTitle><span className="break-words">Autoridade certificadora de {node.name}</span></CardTitle>
          <CardDescription>
            Certificado raiz usado para assinar os certificados deste servidor remoto. É obtido por este painel a
            partir de um dos canais do servidor.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex flex-col items-start gap-3">
            <span className="text-sm text-muted-foreground">
              Importe este certificado nos dispositivos que devem confiar nos certificados emitidos por {node.name}.
            </span>
            <a href={caUrl} download className={buttonVariants({ variant: "outline" })}>
              <Download className="h-4 w-4" />
              Baixar CA
            </a>
          </div>
          <div className="space-y-2">
            <Label htmlFor="remote-ca-port">Porta do painel remoto</Label>
            <Input id="remote-ca-port" value={port} onChange={(event) => setPort(event.target.value)} />
            <p className="break-words text-xs text-muted-foreground">
              Canais: {allAddresses(node).map(peerHost).join(", ")}. Mude a porta só se o painel remoto não usar a 8090.
            </p>
          </div>
        </CardContent>
      </Card>

      <InstallCaCard caUrl={caUrl} installLocal={installLocal} caName={node.name} />
    </div>
  );
}
