import { Link } from "react-router-dom";
import { ArrowLeft, Download, ShieldCheck } from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from "@/components/ui/card";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { PortalCaInstructions } from "@/components/portal/PortalCaInstructions";

// Página pública de instalação da CA local, acessível a partir do
// portal cativo em bindnet.local.com. Sem sessão de propósito: quem acabou de se
// ligar ao Wi-Fi precisa de instalar a CA *antes* de conseguir navegar
// nos sites internos sem aviso de certificado, e nessa altura não tem
// conta nenhuma no painel.
//
// O download é um <a href> direto para GET /api/mesh/ca — a única rota
// de certificado que já era pública por desenho (ver comentário em
// services/backend/internal/cert/certificates_routes.go). Devolve só o
// certificado PÚBLICO da CA, nunca a chave privada, e já vem com
// Content-Disposition: attachment, por isso não é preciso fetch nem
// blob no browser.
export function PortalCaPage() {
  return (
    <div className="portal-surface relative flex min-h-screen items-start justify-center bg-[#06120f] p-4 py-8 text-[#e9fff6] sm:py-14">
      {/* a grelha tem máscara: fica numa camada própria para não apagar o conteúdo */}
      <div aria-hidden="true" className="portal-grid pointer-events-none absolute inset-0 opacity-35" />
      <Card className="relative w-full max-w-lg rounded-2xl border-white/10 bg-[#0b211b]">
        <CardHeader>
          <div className="flex items-center gap-2">
            <span className="flex h-10 w-10 items-center justify-center rounded-2xl bg-[#a8ee63]/10">
              <ShieldCheck className="h-5 w-5 text-[#b8f24a]" />
            </span>
            <CardTitle>Certificado de segurança</CardTitle>
          </div>
          <CardDescription className="leading-6 text-[#c5d9d1]">
            Instale este certificado uma vez para abrir os sites internos desta rede sem avisos de segurança.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-6">
          <div className="rounded-xl border border-white/10 bg-[#061713]/75 p-4 text-sm leading-6 text-[#d0e1da]">
            Esta rede usa uma autoridade de certificação própria. Sem ela instalada, o seu navegador mostra “ligação
            não privada” ao abrir os endereços internos. O ficheiro contém apenas a parte <strong>pública</strong> do
            certificado.
          </div>

          {/* <a> e nao <Button>: o Button deste repo renderiza sempre
              um <button> (nao suporta asChild), e o download precisa de
              ser uma navegacao de verdade. Caminho relativo para
              funcionar em qualquer dominio pelo qual o portal seja
              servido, sem fixar host nenhum. */}
          <a href="/api/mesh/ca" download className={cn(buttonVariants(), "h-11 w-full bg-[#b8f24a] text-[#102017] hover:bg-[#c9ff78]")}>
            <Download className="h-4 w-4" />
            Descarregar certificado
          </a>
          {/* iPhone/iPad: o perfil .mobileconfig abre direto o ecrã de
              instalação no Safari, sem passar pela app Ficheiros. */}
          <a
            href="/api/mesh/ca.mobileconfig"
            className={cn(buttonVariants({ variant: "outline" }), "h-11 w-full border-white/20 bg-transparent text-[#e8fff4] hover:border-white/40 hover:bg-white/5")}
          >
            <Download className="h-4 w-4" />
            Perfil para iPhone / iPad
          </a>

          <div className="space-y-3 rounded-xl border border-white/10 bg-white/[0.04] p-4">
            <p className="text-sm font-semibold text-[#e8fff4]">Como instalar</p>
            <PortalCaInstructions />
          </div>

          <Link
            to="/"
            className={cn(
              buttonVariants({ variant: "ghost" }),
              "h-11 w-full text-[#c5d9d1] hover:bg-white/5",
            )}
          >
            <ArrowLeft className="h-4 w-4" />
            Voltar
          </Link>
        </CardContent>
      </Card>
    </div>
  );
}
