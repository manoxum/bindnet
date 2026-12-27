import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { SelectNative } from "@/components/ui/select-native";
import { defaultTerms } from "@/components/displays/ControlRequestSection";
import { ControlTermsFields } from "@/components/displays/ControlTermsFields";
import { ModeChoice } from "@/components/displays/grid/ModeChoice";
import type { Assignment } from "@/components/displays/grid/useGridActions";
import { holds, type Cell, type Sessions, type Slot } from "@/lib/displayGrid";
import { canRequest, type ControlTerms, type SessionKind } from "@/lib/remoteControl";

interface AssignFormProps {
  cell: Cell;
  slot?: Slot;
  sessions: Sessions;
  busy: boolean;
  onAssign: (assignment: Assignment) => Promise<void>;
  onDone: () => void;
}

// Que nó ocupa a célula e em que modalidade; sem sessão ainda, pede-a aqui.
export function AssignForm({ cell, slot, sessions, busy, onAssign, onDone }: AssignFormProps) {
  const [kind, setKind] = useState<SessionKind>(slot && slot.kind !== "home" ? slot.kind : "control");
  const [chosen, setChosen] = useState(slot?.node?.id ?? "");
  const [terms, setTerms] = useState<ControlTerms>(defaultTerms[slot && slot.kind !== "home" ? slot.kind : "control"]);
  const [password, setPassword] = useState("");
  // Fora: quem só recebe daqui o contrário ou espera uma resposta deste lado.
  const candidates = sessions[kind].filter((node) => holds(node) || canRequest(node));
  const node = candidates.find((item) => item.id === chosen) ?? candidates[0];
  const asks = !!node && canRequest(node);
  const usePassword = asks && kind === "control" && !node.mobile && terms.mode === "send";

  if (!node) return <p className="text-sm text-muted-foreground">Não há nós disponíveis para esta modalidade.</p>;
  const submit = async () => {
    try {
      await onAssign({ id: node.id, kind, cell, terms, password: usePassword ? password : undefined });
      onDone();
    } catch {
      // O pedido que falhou já mostrou o seu aviso; o diálogo fica aberto.
    }
  };

  return (
    <div className="space-y-4">
      <div className="space-y-2">
        <Label htmlFor="cell-node">Computador ou celular</Label>
        <SelectNative id="cell-node" value={node.id} onChange={(event) => setChosen(event.target.value)}>
          {candidates.map((candidate) => (
            <option key={candidate.id} value={candidate.id}>
              {candidate.name}
              {candidate.mobile ? " (celular)" : ""}
            </option>
          ))}
        </SelectNative>
      </div>
      <ModeChoice
        value={kind}
        onChange={(next) => {
          setKind(next);
          setTerms(defaultTerms[next]);
        }}
      />
      {asks && <ControlTermsFields value={terms} onChange={setTerms} peerName={node.name} kind={kind} />}
      {usePassword && (
        <div className="space-y-2">
          <Label htmlFor="cell-password">Senha de acesso (opcional)</Label>
          <Input id="cell-password" type="password" autoComplete="off" value={password} onChange={(event) => setPassword(event.target.value)} />
        </div>
      )}
      <Button className="w-full" disabled={busy} onClick={() => void submit()}>
        {busy ? "A enviar..." : asks && !node.mobile ? "Pedir e colocar aqui" : "Colocar aqui"}
      </Button>
    </div>
  );
}
