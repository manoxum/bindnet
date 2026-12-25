import { Ban, History, MessageSquare, ScrollText, ShieldBan, Shield, Ticket, UserCog, Wifi } from "lucide-react";
import { TabsList, TabsTrigger } from "@/components/ui/tabs";

interface HotspotTabsListProps {
  connectedCount: number;
  blockedCount: number;
}

// HotspotTabsList e so a lista de abas da tela de hotspot (icones +
// contadores) - extraida de pages/Hotspot.tsx para manter aquele
// arquivo dentro do limite de ~200 linhas deste repo (ver CLAUDE.md).
// Continua dentro de <Tabs> no componente pai: TabsList/TabsTrigger
// (Radix) usam contexto React, que atravessa normalmente essa borda
// de componente.
export function HotspotTabsList({ connectedCount, blockedCount }: HotspotTabsListProps) {
  return (
    // Nove abas: em grelha de 2/3 colunas no celular, e em linhas que
    // quebram conforme a largura a partir de sm.
    <TabsList className="grid grid-cols-2 min-[360px]:grid-cols-3 sm:flex [&>button]:gap-1 [&>button]:px-1 sm:[&>button]:gap-2 sm:[&>button]:px-3">
      <TabsTrigger value="connected">
        <Wifi className="hidden h-4 w-4 sm:block" />
        Conectados
        <span className="text-xs tabular-nums text-muted-foreground">
          {connectedCount}
        </span>
      </TabsTrigger>
      <TabsTrigger value="blocked">
        <Ban className="hidden h-4 w-4 sm:block" />
        Bloqueados
        <span className="text-xs tabular-nums text-muted-foreground">
          {blockedCount}
        </span>
      </TabsTrigger>
      <TabsTrigger value="known">
        <History className="h-4 w-4" />
        <span className="sm:hidden">Todos</span>
        <span className="hidden sm:inline">Todos os dispositivos</span>
      </TabsTrigger>
      <TabsTrigger value="profiles">
        <UserCog className="h-4 w-4" />
        Perfis
      </TabsTrigger>
      <TabsTrigger value="isolation">
        <Shield className="h-4 w-4" />
        Isolamento
      </TabsTrigger>
      <TabsTrigger value="content">
        <ShieldBan className="h-4 w-4" />
        Conteúdo
      </TabsTrigger>
      <TabsTrigger value="vouchers">
        <Ticket className="h-4 w-4" />
        Vouchers
      </TabsTrigger>
      <TabsTrigger value="messages">
        <MessageSquare className="h-4 w-4" />
        Avisos
      </TabsTrigger>
      <TabsTrigger value="logs">
        <ScrollText className="h-4 w-4" />
        Logs
      </TabsTrigger>
    </TabsList>
  );
}
