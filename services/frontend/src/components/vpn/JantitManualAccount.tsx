import { useState } from "react";
import { ExternalLink } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import type { JantitCompletion } from "@/components/vpn/jantit-api";
import type { JantitSession } from "@/components/vpn/jantit-types";

interface Props {
  session: JantitSession;
  open: boolean;
  pending: boolean;
  onOpenChange: (open: boolean) => void;
  onConfirm: (input: JantitCompletion) => void;
}

export function JantitManualAccount({ session, open, pending, onOpenChange, onConfirm }: Props) {
  const [username, setUsername] = useState(`${session.username}-vpnjantit.com`);
  const [password, setPassword] = useState(session.password);
  const [showPassword, setShowPassword] = useState(false);
  return (
    <details open={open} onToggle={(e) => onOpenChange(e.currentTarget.open)} className="space-y-3 rounded-md border p-3">
      <summary className="cursor-pointer text-sm font-medium">Resolver no site oficial e continuar</summary>
      <p className="text-sm text-muted-foreground">
        Verifique primeiro se a conta já foi criada. Se necessário, crie-a no site oficial com o utilizador{" "}
        <strong className="break-all">{session.username}</strong> e a palavra-passe abaixo.
        Depois confirme o utilizador completo apresentado pelo Jantit. O Bindnet descarrega e importa o perfil.
      </p>
      <a className="inline-flex items-center gap-1 text-sm text-primary underline" href={session.challenge.url} target="_blank" rel="noreferrer noopener">
        Abrir criação da conta <ExternalLink className="h-3.5 w-3.5" />
      </a>
      <div className="grid gap-3 sm:grid-cols-2">
        <div className="space-y-1">
          <Label htmlFor="jantit-account">Utilizador completo da VPN</Label>
          <Input id="jantit-account" disabled={pending} value={username} onChange={(e) => setUsername(e.target.value)} autoComplete="off" />
        </div>
        <div className="space-y-1">
          <Label htmlFor="jantit-password">Palavra-passe da conta</Label>
          <Input id="jantit-password" disabled={pending} type={showPassword ? "text" : "password"} value={password} onChange={(e) => setPassword(e.target.value)} autoComplete="new-password" />
          <Button type="button" size="sm" variant="ghost" onClick={() => setShowPassword((value) => !value)}>
            {showPassword ? "Ocultar palavra-passe" : "Mostrar palavra-passe"}
          </Button>
        </div>
      </div>
      <Button type="button" disabled={pending || !username || !password} onClick={() => onConfirm({ manual: true, username, password })}>
        Já criei a conta — continuar
      </Button>
    </details>
  );
}
