import { useState } from "react";
import { KeyRound, Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { AccessPasswordDialog } from "@/components/displays/AccessPasswordDialog";
import { useAccessPasswordMutations, useAccessPasswords, type AccessPassword } from "@/lib/accessPasswords";
import type { ControlNode } from "@/lib/remoteControl";

// Senhas geridas num só sítio: cada uma liga-se aos nós que a podem usar.
export function AccessPasswords({ nodes }: { nodes: ControlNode[] }) {
  const passwords = useAccessPasswords();
  const { remove, removeLegacy } = useAccessPasswordMutations();
  const [editing, setEditing] = useState<AccessPassword | "new" | null>(null);
  const [removing, setRemoving] = useState<AccessPassword | null>(null);
  const legacy = nodes.filter((node) => node.password && !node.passwordId);
  const names = (ids: string[]) => ids.map((id) => nodes.find((node) => node.id === id)?.name).filter(Boolean).join(", ") || "Nenhum nó";

  return (
    <div className="space-y-3">
      <ul className="divide-y rounded-lg border bg-card">
        {passwords.data?.length === 0 && legacy.length === 0 && <li className="p-4 text-sm text-muted-foreground">Sem senhas: cada pedido é aprovado aqui.</li>}
        {passwords.isError && <li className="p-4 text-sm text-destructive">Não foi possível ler as senhas: {passwords.error.message}</li>}
        {passwords.data?.map((password) => (
          <li key={password.id} className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
            <div className="flex min-w-0 items-center gap-3">
              <KeyRound className="h-5 w-5 shrink-0 text-muted-foreground" aria-hidden />
              <div className="min-w-0">
                <p className="truncate font-medium" title={password.name}>{password.name}</p>
                <p className="break-words text-xs text-muted-foreground">
                  {names(password.nodes)} · {password.screen ? "com ecrã e som" : "só rato e teclado"}
                </p>
              </div>
            </div>
            <div className="flex flex-wrap gap-2 sm:shrink-0">
              <Button size="sm" variant="ghost" onClick={() => setRemoving(password)} aria-label={`Apagar a senha ${password.name}`}>Apagar</Button>
              <Button size="sm" variant="outline" onClick={() => setEditing(password)} aria-label={`Alterar a senha ${password.name}`}>Alterar</Button>
            </div>
          </li>
        ))}
        {legacy.map((node) => (
          <li key={node.id} className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
            <p className="min-w-0 text-sm">
              <span className="font-medium">{node.name}</span>
              <span className="block text-xs text-muted-foreground">Senha antiga, só deste nó.</span>
            </p>
            <Button size="sm" variant="ghost" disabled={removeLegacy.isPending} onClick={() => removeLegacy.mutate(node.id)}>Retirar</Button>
          </li>
        ))}
      </ul>
      <Button size="sm" onClick={() => setEditing("new")}>
        <Plus className="h-4 w-4" />
        Nova senha
      </Button>
      {editing && <AccessPasswordDialog password={editing === "new" ? undefined : editing} nodes={nodes} onClose={() => setEditing(null)} />}
      <ConfirmDialog
        open={!!removing}
        onOpenChange={(open) => !open && setRemoving(null)}
        title="Apagar senha"
        description={`«${removing?.name}» deixa de abrir este computador em todos os nós ligados.`}
        confirmLabel="Apagar"
        variant="destructive"
        pending={remove.isPending}
        onConfirm={() => removing && remove.mutate(removing.id, { onSuccess: () => setRemoving(null) })}
      />
    </div>
  );
}
