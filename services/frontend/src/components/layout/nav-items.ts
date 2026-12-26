import {
  LayoutDashboard,
  Wifi,
  Globe,
  ShieldCheck,
  Network,
  Cable,
  Settings,
  Plug,
  Server,
  ShieldBan,
  ScrollText,
  BarChart3,
  Activity,
  FolderOpen,
  DatabaseBackup,
  Lock,
  MonitorSmartphone,
  type LucideIcon,
} from "lucide-react";
import type { AreaId } from "@/lib/areas";

export interface NavItem {
  to: string;
  label: string;
  icon: LucideIcon;
  /** Uma frase para o card da página inicial. */
  description: string;
}

export interface NavGroup {
  label: string;
  /** Sem área = grupo sempre visível (Geral, Sistema). */
  area?: AreaId;
  items: NavItem[];
}

export const navGroups: NavGroup[] = [
  {
    label: "Geral",
    items: [{ to: "/overview", label: "Visão geral", icon: LayoutDashboard, description: "Estado do servidor, serviços e rede num relance." }],
  },
  {
    label: "Rede local",
    area: "network",
    items: [
      { to: "/hotspot", label: "Hotspot", icon: Wifi, description: "Rede Wi-Fi partilhada: dispositivos, perfis, vouchers e limites." },
      { to: "/statistics", label: "Estatísticas", icon: BarChart3, description: "Consumo de dados por dia e os dispositivos que mais usam." },
      { to: "/vpn", label: "VPN", icon: Lock, description: "Saída por túneis OpenVPN para os dispositivos do hotspot, com perfis e servidores públicos." },
    ],
  },
  {
    label: "DNS e conteúdo",
    area: "content",
    items: [
      { to: "/dns", label: "DNS", icon: Globe, description: "Domínios locais, encaminhamento e resolução do servidor." },
      { to: "/filters", label: "Filtros", icon: ShieldBan, description: "Bloqueio de anúncios e rastreadores, e horários parentais." },
      { to: "/dns-queries", label: "Consultas DNS", icon: ScrollText, description: "Consultas DNS em tempo real, com bloqueios assinalados." },
    ],
  },
  {
    label: "Desenvolvimento",
    area: "dev",
    items: [
      { to: "/certificates", label: "Certificados", icon: ShieldCheck, description: "CA local e certificados HTTPS para os seus domínios." },
      { to: "/nginx", label: "Nginx", icon: Server, description: "Sites do nginx de borda: editar, ativar e recarregar." },
      { to: "/http-requests", label: "Pedidos HTTP", icon: ScrollText, description: "Inspetor dos pedidos que passam pelo nginx." },
      { to: "/tunnels", label: "Túneis", icon: Cable, description: "Publicar serviços na Internet pelo Pangolin, com links temporários." },
    ],
  },
  {
    label: "Malha Bindnet",
    area: "mesh",
    items: [
      { to: "/bindnets", label: "Bindnets", icon: Network, description: "Outros Bindnets: emparelhamentos, rotas e serviços partilhados." },
      { to: "/displays", label: "Ecrãs", icon: MonitorSmartphone, description: "Controle remoto: um só rato e teclado para vários computadores e celulares, e ver o ecrã deles." },
    ],
  },
  {
    label: "Serviços",
    area: "services",
    items: [
      { to: "/monitor", label: "Monitor", icon: Activity, description: "Disponibilidade de sites e serviços, e notificações." },
      { to: "/files", label: "Ficheiros", icon: FolderOpen, description: "Partilhar e receber ficheiros na rede por link ou QR." },
      { to: "/integrations", label: "Integrações", icon: Plug, description: "Aplicações ligadas ao Bindnet, como o KaxaFirme." },
    ],
  },
  {
    label: "Sistema",
    items: [
      { to: "/backups", label: "Cópias de segurança", icon: DatabaseBackup, description: "Cópias cifradas da configuração, manuais ou automáticas." },
      { to: "/settings", label: "Configurações", icon: Settings, description: "Áreas ativas, fuso horário e preferências do painel." },
    ],
  },
];

/** Todos os itens, independentemente das áreas ativas (título do header). */
export const navItems: NavItem[] = navGroups.flatMap((group) => group.items);
