import { useEffect, useState } from "react";
import { Clock } from "lucide-react";
import { remainingText } from "@/lib/controlText";

// Tempo que falta ao acordo; avança sozinho entre leituras do servidor.
export function RemainingValidity({ expiresAt }: { expiresAt?: string }) {
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 10000);
    return () => window.clearInterval(timer);
  }, []);
  return (
    <span className="inline-flex items-center gap-1.5 text-xs text-muted-foreground" title={expiresAt && new Date(expiresAt).toLocaleString()}>
      <Clock className="h-3.5 w-3.5 shrink-0" />
      {remainingText(expiresAt, now)}
    </span>
  );
}
