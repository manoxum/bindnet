import { useState } from "react";
import { useParams } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { CheckCircle2, Inbox } from "lucide-react";
import { FileUploadButton } from "@/components/files/FileUploadButton";
import { api } from "@/lib/api";

interface BoxInfo {
  name: string;
  expiresAt: string;
  files: number;
}

// Página pública (portal) de uma caixa de receção: escolher ficheiros e
// enviá-los para o servidor Bindnet, sem login.
export function PortalDropBoxPage() {
  const { box = "" } = useParams();
  const [sent, setSent] = useState(0);
  const info = useQuery<BoxInfo>({ queryKey: ["dropbox", box], queryFn: () => api.get(`/files/box/${box}`), retry: false });

  return (
    <main className="portal-surface flex min-h-screen items-center justify-center bg-[#071613] p-4 text-[#dff8ee] sm:p-6">
      <div className="w-full max-w-md space-y-5 rounded-2xl border border-white/10 bg-white/[0.04] p-6 text-center sm:p-8">
        <Inbox className="mx-auto h-10 w-10 text-[#a8ee63]" />
        {info.isError ? (
          <p className="text-sm">Esta caixa de receção não existe ou já expirou.</p>
        ) : (
          <>
            <div>
              <h1 className="text-xl font-semibold [overflow-wrap:anywhere]">{info.data?.name ?? "Caixa de receção"}</h1>
              {info.data && (
                <p className="mt-1 text-sm text-[#dff8ee]/70">
                  Aberta até {new Date(info.data.expiresAt).toLocaleString("pt-PT")}. Até 128 MB por ficheiro.
                </p>
              )}
            </div>
            <FileUploadButton url={`/api/files/box/${box}`} label="Escolher ficheiros" onUploaded={() => setSent((n) => n + 1)} />
            {sent > 0 && (
              <p className="flex items-center justify-center gap-2 text-sm text-[#a8ee63]">
                <CheckCircle2 className="h-4 w-4" />
                {sent} ficheiro(s) enviado(s).
              </p>
            )}
          </>
        )}
      </div>
    </main>
  );
}
