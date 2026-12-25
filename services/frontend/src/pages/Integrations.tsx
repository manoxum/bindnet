import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import { api } from "@/lib/api";
import { usePageHeader } from "@/hooks/usePageHeader";
import { Button } from "@/components/ui/button";
import {
  TokenList,
  type IntegrationToken,
} from "@/components/integrations/TokenList";
import { TokenIssueDialog } from "@/components/integrations/TokenIssueDialog";
import { ApplicationsTab } from "@/components/integrations/ApplicationsTab";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
export function IntegrationsPage() {
  usePageHeader({
    title: "Integrações",
    description:
      "Aplicações compatíveis e acesso de aplicações externas à API do Bindnet.",
  });
  const qc = useQueryClient();
  const query = useQuery({
    queryKey: ["integration-tokens"],
    queryFn: () => api.get<IntegrationToken[]>("/integrations/tokens"),
  });
  const [open, setOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const refresh = async () => {
    await qc.invalidateQueries({ queryKey: ["integration-tokens"] });
  };
  const [pendingRevoke, setPendingRevoke] = useState<IntegrationToken | null>(null);
  async function revoke(item: IntegrationToken) {
    setBusy(true);
    setError("");
    try {
      await api.del(`/integrations/tokens/${item.id}`);
      await refresh();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Não foi possível revogar.");
    } finally {
      setBusy(false);
    }
  }
  return (
    <Tabs defaultValue="applications" className="space-y-5">
      <TabsList>
        <TabsTrigger value="applications">Aplicações</TabsTrigger>
        <TabsTrigger value="tokens">API Token</TabsTrigger>
      </TabsList>
      <TabsContent value="applications">
        <ApplicationsTab />
      </TabsContent>
      <TabsContent value="tokens" className="space-y-5">
        <div className="flex flex-col gap-4 rounded-lg border bg-card p-5 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h2 className="text-base font-semibold">API Token</h2>
            <p className="mt-1 text-sm text-muted-foreground">
              Emita tokens independentes, acompanhe o uso e revogue acessos
              individualmente.
            </p>
          </div>
          <Button size="sm" className="shrink-0 self-start" onClick={() => setOpen(true)}>
            <Plus className="h-4 w-4" />
            Emitir token
          </Button>
        </div>
        {(error || query.isError) && (
          <p role="alert" className="text-sm text-destructive">
            {error || "Não foi possível carregar os tokens."}
          </p>
        )}
        {query.isLoading ? (
          <p className="text-sm text-muted-foreground">A carregar tokens...</p>
        ) : (
          <TokenList
            items={query.data ?? []}
            busy={busy}
            onRevoke={setPendingRevoke}
          />
        )}
        <p className="text-xs text-muted-foreground">
          Os tokens autorizam a API de certificados. Não autorizam operações de
          hotspot ou rede.
        </p>
        {open && (
          <TokenIssueDialog onClose={() => setOpen(false)} onIssued={refresh} />
        )}
        <ConfirmDialog
          open={pendingRevoke !== null}
          onOpenChange={(next) => !next && setPendingRevoke(null)}
          title={`Revogar o token ${pendingRevoke?.name ?? ""}?`}
          description="As aplicações que usam este token deixam de ter acesso."
          confirmLabel="Revogar"
          variant="destructive"
          pending={busy}
          onConfirm={() => {
            const item = pendingRevoke;
            setPendingRevoke(null);
            if (item) void revoke(item);
          }}
        />
      </TabsContent>
    </Tabs>
  );
}
