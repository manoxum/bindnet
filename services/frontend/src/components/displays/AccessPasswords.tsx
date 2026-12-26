import { useState, type FormEvent } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { KeyRound } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { api } from "@/lib/api";
import type { ControlNode } from "@/lib/remoteControl";

interface Change {
  id: string;
  password: string;
  screen: boolean;
}

function useSetPassword() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, ...body }: Change) => api.put<ControlNode>(`/remote-control/nodes/${encodeURIComponent(id)}/password`, body),
    onSuccess: (_, { password }) => toast.success(password ? "Senha guardada." : "Senha retirada."),
    onError: (error: Error) => toast.error("Senha não guardada", { description: error.message }),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: ["remote-control"] }),
  });
}

// Uma senha por nó: quem a souber controla este computador sem ninguém aceitar.
export function AccessPasswords({ nodes }: { nodes: ControlNode[] }) {
  const [editing, setEditing] = useState<ControlNode | null>(null);
  const save = useSetPassword();

  return (
    <>
      <ul className="divide-y rounded-lg border bg-card">
        {nodes.map((node) => (
          <li key={node.id} className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
            <div className="flex min-w-0 items-center gap-3">
              <KeyRound className="h-5 w-5 shrink-0 text-muted-foreground" aria-hidden />
              <div className="min-w-0">
                <p className="truncate font-medium" title={node.name}>{node.name}</p>
                <p className="text-xs text-muted-foreground">
                  {!node.password ? "Sem senha: cada pedido é aprovado aqui." : node.passwordScreen ? "Entra com a senha, com ecrã e som." : "Entra com a senha, só rato e teclado."}
                </p>
              </div>
            </div>
            <div className="flex flex-wrap gap-2 sm:shrink-0">
              {node.password && (
                <Button size="sm" variant="ghost" disabled={save.isPending} onClick={() => save.mutate({ id: node.id, password: "", screen: false })}>Retirar</Button>
              )}
              <Button size="sm" variant="outline" onClick={() => setEditing(node)} aria-label={`${node.password ? "Alterar" : "Definir"} a senha de ${node.name}`}>
                {node.password ? "Alterar senha" : "Definir senha"}
              </Button>
            </div>
          </li>
        ))}
      </ul>
      {editing && <PasswordDialog node={editing} onClose={() => setEditing(null)} />}
    </>
  );
}

function PasswordDialog({ node, onClose }: { node: ControlNode; onClose: () => void }) {
  const save = useSetPassword();
  const [password, setPassword] = useState("");
  const [screen, setScreen] = useState(node.password ? node.passwordScreen : true);
  const submit = (event: FormEvent) => {
    event.preventDefault();
    save.mutate({ id: node.id, password, screen }, { onSuccess: onClose });
  };

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent>
        <form onSubmit={submit} className="space-y-4">
          <DialogHeader>
            <DialogTitle>Senha para {node.name}</DialogTitle>
            <DialogDescription>Quem usar esse nó e souber a senha passa a controlar este computador sem ninguém aceitar.</DialogDescription>
          </DialogHeader>
          <div className="space-y-2">
            <Label htmlFor="access-password">Senha nova (mínimo 8 caracteres)</Label>
            <Input id="access-password" type="password" autoComplete="new-password" required minLength={8} maxLength={128} value={password} onChange={(event) => setPassword(event.target.value)} />
          </div>
          <div className="flex items-center justify-between gap-3">
            <Label htmlFor="access-screen">Também vê o ecrã e ouve o som</Label>
            <Switch id="access-screen" checked={screen} onCheckedChange={setScreen} />
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={onClose}>Cancelar</Button>
            <Button type="submit" disabled={save.isPending}>Guardar</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
