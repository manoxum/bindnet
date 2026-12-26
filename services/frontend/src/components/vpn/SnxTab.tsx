import { SnxAccessCard } from "@/components/vpn/SnxAccessCard";
import { SnxConnectionCard } from "@/components/vpn/SnxConnectionCard";
import { useSnx } from "@/components/vpn/useSnx";

export function SnxTab() {
  const snx = useSnx();
  if (!snx.data) {
    if (snx.isError) return <p role="alert" className="text-sm text-destructive">Não foi possível carregar a rede interna.</p>;
    return <div className="h-64 animate-pulse rounded-lg border bg-muted/30" />;
  }
  const { status, access, conflicts, problem } = snx.data;
  return (
    <div className="space-y-6">
      {!status && <p role="alert" className="text-sm text-destructive">O serviço vpn-snx não responde. Verifique o contentor.</p>}
      {problem && <p role="alert" className="text-sm text-destructive">{problem}</p>}
      {conflicts.length > 0 && (
        <p role="alert" className="text-sm text-warning">
          A rede deste computador sobrepõe-se à rede interna, e a local ganha:{" "}
          {conflicts.map((c) => `${c.local} (${c.device}) sobre ${c.network}`).join("; ")}.
        </p>
      )}
      {status && <SnxConnectionCard status={status} />}
      <SnxAccessCard access={access} />
    </div>
  );
}
