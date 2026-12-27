import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { SelectNative } from "@/components/ui/select-native";
import { defaultTerms } from "@/components/displays/ControlRequestSection";
import { ControlTermsFields } from "@/components/displays/ControlTermsFields";
import { useRemoteControlMutations, type ControlNode, type SessionKind } from "@/lib/remoteControl";

// Pedir o controle de (ou por) um nó já emparelhado que ainda não tem acordo.
export function RequestControlDialog({ candidates, onClose, kind = "control" }: { candidates: ControlNode[]; onClose: () => void; kind?: SessionKind }) {
  const { request } = useRemoteControlMutations(kind);
  const [chosen, setChosen] = useState(candidates[0]?.id ?? "");
  const [terms, setTerms] = useState(defaultTerms[kind]);
  const node = candidates.find((candidate) => candidate.id === chosen) ?? candidates[0];
  const [password, setPassword] = useState("");
  // A senha só abre o sentido «eu controlo» e não se usa com um celular.
  const usePassword = kind === "control" && Boolean(node) && !node.mobile && terms.mode === "send";

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{kind === "control" ? "Adicionar controle" : "Adicionar ecrã externo"}</DialogTitle>
          <DialogDescription>
            {!node
              ? "Todos os nós emparelhados já têm esta sessão ou um pedido por responder."
              : node.mobile
                ? `Vale logo: ${node.name} não precisa de aceitar.`
                : `${node.name} tem de aceitar o pedido no painel dele.`}
          </DialogDescription>
        </DialogHeader>
        {node && (
          <div className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="control-node">Computador ou celular</Label>
              <SelectNative id="control-node" value={node.id} onChange={(event) => setChosen(event.target.value)}>
                {candidates.map((candidate) => (
                  <option key={candidate.id} value={candidate.id}>
                    {candidate.name}
                    {candidate.mobile ? " (celular)" : ""}
                  </option>
                ))}
              </SelectNative>
            </div>
            <ControlTermsFields value={terms} onChange={setTerms} peerName={node.name} kind={kind} />
            {usePassword && (
              <div className="space-y-2">
                <Label htmlFor="control-password">Senha de acesso (opcional)</Label>
                <Input id="control-password" type="password" autoComplete="off" value={password} onChange={(event) => setPassword(event.target.value)} />
                <p className="text-xs text-muted-foreground">Com a senha que {node.name} definiu para este computador, ninguém precisa de aceitar lá.</p>
              </div>
            )}
          </div>
        )}
        <DialogFooter>
          <Button variant="outline" onClick={onClose}>
            {node ? "Cancelar" : "Fechar"}
          </Button>
          {node && (
            <Button disabled={request.isPending} onClick={() => request.mutate({ id: node.id, terms, password: usePassword ? password : undefined }, { onSuccess: onClose })}>
              {request.isPending ? "A enviar..." : node.mobile ? "Ativar" : "Enviar pedido"}
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
