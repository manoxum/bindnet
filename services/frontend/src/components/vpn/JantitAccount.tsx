import { useRef, useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Button } from "@/components/ui/button";
import { JantitCaptcha } from "@/components/vpn/JantitCaptcha";
import { JantitManualAccount } from "@/components/vpn/JantitManualAccount";
import { completeJantit, JantitError, type JantitCompletion } from "@/components/vpn/jantit-api";
import { VPN_KEYS } from "@/components/vpn/useVpn";
import type { JantitSession } from "@/components/vpn/jantit-types";

export function JantitAccount({ session, onDone }: { session: JantitSession; onDone: () => void }) {
  const client = useQueryClient();
  const inFlight = useRef(false);
  const [manualOpen, setManualOpen] = useState(false);
  const [showCaptcha, setShowCaptcha] = useState(true);
  const [done, setDone] = useState(false);
  const complete = useMutation({
    mutationFn: (input: JantitCompletion) => completeJantit(session.id, input),
    onSuccess: (result) => {
      if (result.profile) { setDone(true); client.invalidateQueries({ queryKey: VPN_KEYS.overview }); }
    },
    onError: (error) => {
      setManualOpen(!(error instanceof JantitError) || (!error.retryable && !error.accountCreated));
    },
  });
  const submit = (input: JantitCompletion) => {
    if (inFlight.current) return;
    inFlight.current = true;
    setShowCaptcha(false);
    complete.mutate(input, { onSettled: () => { inFlight.current = false; } });
  };
  if (done) return (
    <div className="space-y-3" role="status">
      <p>Perfil importado. Já pode selecioná-lo em Perfis ou num perfil dinâmico.</p>
      <Button variant="outline" onClick={onDone}>Adicionar outra conta</Button>
    </div>
  );
  const failure = complete.error instanceof JantitError ? complete.error : undefined;
  return (
    <div className="space-y-4">
      <p className="text-sm text-muted-foreground">Servidor {session.server}. Esta operação expira em 15 minutos. A conta gratuita tem a validade indicada pelo Jantit.</p>
      {complete.isPending && <p role="status">A criar a conta ou a importar o perfil…</p>}
      {showCaptcha && !manualOpen && !complete.isPending && (
        <JantitCaptcha siteKey={session.challenge.siteKey} onToken={(token) => submit({ token })} />
      )}
      {complete.error && <p role="alert" className="break-words text-sm text-destructive">{complete.error.message}</p>}
      {failure?.retryable && !complete.isPending && (
        <Button type="button" variant="outline" onClick={() => { complete.reset(); setManualOpen(false); setShowCaptcha(true); }}>
          Tentar CAPTCHA novamente
        </Button>
      )}
      {failure?.accountCreated && !complete.isPending && (
        <Button type="button" onClick={() => submit({})}>Repetir importação</Button>
      )}
      <JantitManualAccount session={session} open={manualOpen} pending={complete.isPending} onOpenChange={setManualOpen} onConfirm={submit} />
      <Button type="button" variant="ghost" disabled={complete.isPending} onClick={onDone}>Voltar à escolha de servidor</Button>
    </div>
  );
}
