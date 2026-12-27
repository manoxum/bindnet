import { useState, type FormEvent } from "react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { useAccessPasswordMutations, type AccessPassword } from "@/lib/accessPasswords";
import type { ControlNode } from "@/lib/remoteControl";

interface AccessPasswordDialogProps {
  password?: AccessPassword;
  nodes: ControlNode[];
  onClose: () => void;
}

export function AccessPasswordDialog({ password, nodes, onClose }: AccessPasswordDialogProps) {
  const { save } = useAccessPasswordMutations();
  const [name, setName] = useState(password?.name ?? "");
  const [secret, setSecret] = useState("");
  const [screen, setScreen] = useState(password?.screen ?? true);
  const [chosen, setChosen] = useState<string[]>(password?.nodes ?? []);
  const toggle = (id: string) => setChosen((current) => (current.includes(id) ? current.filter((item) => item !== id) : [...current, id]));
  const submit = (event: FormEvent) => {
    event.preventDefault();
    save.mutate({ id: password?.id, input: { name, password: secret, screen, nodes: chosen } }, { onSuccess: onClose });
  };

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto">
        <form onSubmit={submit} className="space-y-4">
          <DialogHeader>
            <DialogTitle>{password ? "Alterar senha" : "Nova senha de acesso"}</DialogTitle>
            <DialogDescription>Quem usar um dos nós escolhidos e souber a senha passa a controlar este computador sem ninguém aceitar.</DialogDescription>
          </DialogHeader>
          <div className="space-y-2">
            <Label htmlFor="password-name">Nome</Label>
            <Input id="password-name" required maxLength={60} value={name} onChange={(event) => setName(event.target.value)} />
          </div>
          <div className="space-y-2">
            <Label htmlFor="password-secret">{password ? "Senha nova (vazia mantém a atual)" : "Senha (mínimo 8 caracteres)"}</Label>
            <Input id="password-secret" type="password" autoComplete="new-password" required={!password} minLength={8} maxLength={128} value={secret} onChange={(event) => setSecret(event.target.value)} />
          </div>
          <div className="flex items-center justify-between gap-3">
            <Label htmlFor="password-screen">Também vê o ecrã e ouve o som</Label>
            <Switch id="password-screen" checked={screen} onCheckedChange={setScreen} />
          </div>
          <fieldset className="space-y-1 rounded-md border p-3">
            <legend className="px-1 text-sm font-medium">Nós que a podem usar</legend>
            {nodes.map((node) => (
              <label key={node.id} className="flex items-start gap-2 text-sm">
                <input type="checkbox" className="mt-1" checked={chosen.includes(node.id)} onChange={() => toggle(node.id)} />
                <span className="min-w-0 break-words">
                  {node.name}
                  {node.password && node.passwordId !== password?.id && <span className="block text-xs text-muted-foreground">Já tem outra senha: esta substitui-a.</span>}
                </span>
              </label>
            ))}
          </fieldset>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={onClose}>Cancelar</Button>
            <Button type="submit" disabled={save.isPending}>Guardar</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
