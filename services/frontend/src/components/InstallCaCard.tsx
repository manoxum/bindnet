import { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { HardDriveDownload, ShieldCheck } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from "@/components/ui/card";
import { api, ApiError } from "@/lib/api";
import {
  linuxQuickCommand,
  publicCaUrl,
  macosQuickCommand,
  manualInstallSteps,
  windowsQuickCommand,
} from "@/components/ca-install/ca-install-commands";
import { InstallCaManualPanel } from "@/components/ca-install/InstallCaManualPanel";
import { CaMobileQrPanel } from "@/components/ca-install/CaMobileQrPanel";
import { InstallCaQuickCommandPanel } from "@/components/ca-install/InstallCaQuickCommandPanel";

type Os = "windows" | "macos" | "linux" | "mobile";

const osLabels: Record<Os, string> = {
  windows: "Windows",
  macos: "macOS",
  linux: "Linux",
  mobile: "Telemóvel (QR)",
};

type BrowserTrustResult = {
  store: string;
  path: string;
  installed: boolean;
  error?: string;
};

export type InstallLocalCAResult = {
  path: string;
  output?: string;
  browserStores?: BrowserTrustResult[];
};

function browserStoresSummary(browserStores?: BrowserTrustResult[]) {
  if (!browserStores || browserStores.length === 0) return "";
  const installed = browserStores.filter((store) => store.installed);
  if (installed.length === 0) return "";
  const stores = [...new Set(installed.map((store) => store.store))];
  return ` e nas stores de ${stores.join(", ")}`;
}

export type InstallCaCardProps = {
  // URL pública da CA (comandos e download); omissão: a CA deste servidor.
  caUrl?: string;
  // Instala neste computador; omissão: a CA deste servidor.
  installLocal?: () => Promise<InstallLocalCAResult>;
  caName?: string;
};

export function InstallCaCard({ caUrl, installLocal: install, caName }: InstallCaCardProps = {}) {
  const [os, setOs] = useState<Os>("windows");
  const url = caUrl ?? publicCaUrl();
  const downloadUrl = caUrl ?? "/api/certificates/ca";
  const installLocal = useMutation({
    mutationFn: () => (install ? install() : api.post<InstallLocalCAResult>("/certificates/ca/install-local")),
    onSuccess: (result) =>
      toast.success(
        `CA${caName ? ` de ${caName}` : ""} instalada em ${result.path}${browserStoresSummary(result.browserStores)}`,
      ),
    onError: (error) =>
      toast.error(error instanceof ApiError ? error.message : "Falha ao instalar CA neste computador"),
  });

  return (
    <Card>
      <CardHeader>
        <CardTitle>Instalar CA neste computador</CardTitle>
        <CardDescription>
          Use o worker para confiar nesta CA no servidor Linux atual, ou escolha abaixo como instalar em outro
          dispositivo: baixando o certificado para instalar manualmente, ou copiando um comando que baixa e instala
          tudo automaticamente.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="flex flex-col items-start gap-3 rounded-lg border p-4">
          <div className="flex gap-3">
            <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-muted">
              <ShieldCheck className="h-4 w-4 text-muted-foreground" />
            </div>
            <div className="min-w-0 space-y-1">
              <p className="text-sm font-medium">Instalação local via worker</p>
              <p className="text-sm text-muted-foreground">
                Grava a CA no armazém de confiança Linux deste host, executa update-ca-certificates e importa a CA
                nas stores próprias do Chrome/Chromium e do Firefox do usuário que roda o painel.
              </p>
            </div>
          </div>
          <Button onClick={() => installLocal.mutate()} disabled={installLocal.isPending}>
            <HardDriveDownload className="h-4 w-4" />
            {installLocal.isPending ? "Instalando..." : "Instalar localmente"}
          </Button>
        </div>

        <div className="flex flex-wrap gap-2" role="group" aria-label="Sistema">
          {(Object.keys(osLabels) as Os[]).map((key) => (
            <Button key={key} size="sm" variant={os === key ? "secondary" : "ghost"} aria-pressed={os === key} onClick={() => setOs(key)}>
              {osLabels[key]}
            </Button>
          ))}
        </div>

        {os === "windows" && (
          <div className="space-y-6 border-t pt-5">
            <InstallCaManualPanel steps={manualInstallSteps.windows} downloadUrl={downloadUrl} />
            <InstallCaQuickCommandPanel
              command={windowsQuickCommand(url)}
              note="Cole no PowerShell aberto como Administrador."
            />
          </div>
        )}

        {os === "macos" && (
          <div className="space-y-6 border-t pt-5">
            <InstallCaManualPanel steps={manualInstallSteps.macos} downloadUrl={downloadUrl} />
            <InstallCaQuickCommandPanel command={macosQuickCommand(url)} note="Cole no Terminal." />
          </div>
        )}

        {os === "linux" && (
          <div className="space-y-6 border-t pt-5">
            <InstallCaManualPanel steps={manualInstallSteps.linux} downloadUrl={downloadUrl} />
            <InstallCaQuickCommandPanel command={linuxQuickCommand(url)} note="Cole no terminal." />
          </div>
        )}

        {os === "mobile" && <CaMobileQrPanel caUrl={caUrl} downloadUrl={downloadUrl} />}
      </CardContent>
    </Card>
  );
}
