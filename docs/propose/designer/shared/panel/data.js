// Dados inventados do painel inteiro. As páginas são as de hoje (services/bindnet-frontend/…/navigation/nav-spaces).
const SPACES = [
  { key: "rede", name: "Rede", icon: "net", hue: 159, live: "7 ligados", say: "Wi-Fi a partilhar", pages: [["Wi-Fi", "wifi", "7 ligados"], ["Consumo", "chart", "18 GB hoje"], ["VPN", "shield", "Desligada"], ["Router", "route", "Ligado"]] },
  { key: "dns", name: "DNS", icon: "globe", hue: 210, live: "1 204 bloqueados", say: "Nomes e filtros", pages: [["Nomes", "globe", "14 domínios"], ["Filtros", "shield", "3 listas"], ["Ao vivo", "pulse", "12 por segundo"]] },
  { key: "sites", name: "Sites", icon: "window", hue: 262, live: "9 no ar", say: "Tudo a responder", pages: [["Sites", "window", "9 no ar"], ["Internet", "share", "2 publicados"], ["Projetos", "grid", "1 a correr"], ["Certificados", "cert", "Válidos"], ["Pedidos", "route", "340 por minuto"]] },
  { key: "nos", name: "Nós", icon: "nodes", hue: 36, live: "3 ligados", say: "1 pedido à espera", ask: 1, pages: [["Ligados", "nodes", "3 ligados"], ["Pastas", "folder", "5 pastas"], ["Ecrãs", "monitor", "2 monitores extra"], ["Utilizadores remotos", "users", "2 pessoas"], ["Som", "sound", "Coluna da sala"], ["Terminal", "terminal", "Autorizado em 1"], ["Celular", "phone", "4 avisos"], ["Câmara e micro", "cam", "Desligados"]] },
  { key: "ficheiros", name: "Ficheiros", icon: "folder", hue: 340, live: "2 a receber", say: "Partilha por link", pages: [["Ficheiros", "folder", "6 links"], ["Histórico", "history", "48 este mês"]] },
  { key: "sistema", name: "Sistema", icon: "sliders", hue: 220, live: "Tudo bem", say: "Cópia feita às 03:00", pages: [["Monitor", "pulse", "12 a responder"], ["Aplicações", "grid", "1 ligada"], ["Cópias", "copy", "Hoje, 03:00"], ["Testes", "check", "3 por ver"], ["Configurações", "sliders", ""]] },
];
const DEVICES = [
  { id: 1, name: "Telemóvel da Ana", icon: "phone", hue: 340, rate: 12.4, used: 3.1, cap: 0, mac: "02:00:5e:00:53:01" }, { id: 2, name: "Portátil do estúdio", icon: "monitor", hue: 210, rate: 34.8, used: 9.2, cap: 50, mac: "02:00:5e:00:53:02" },
  { id: 3, name: "TV da sala", icon: "monitor", hue: 262, rate: 21.5, used: 4.7, cap: 0, mac: "02:00:5e:00:53:03" }, { id: 4, name: "Tablet do Rui", icon: "phone", hue: 36, rate: 0.6, used: 0.4, cap: 10, mac: "02:00:5e:00:53:04" },
  { id: 5, name: "Impressora", icon: "file", hue: 220, rate: 0, used: 0.1, cap: 0, mac: "02:00:5e:00:53:05" }, { id: 6, name: "Convidado", icon: "user", hue: 159, rate: 2.2, used: 0.3, cap: 5, mac: "02:00:5e:00:53:06", left: "1 h 20 min" },
  { id: 7, name: "Câmara da porta", icon: "cam", hue: 190, rate: 1.9, used: 0.9, cap: 0, mac: "02:00:5e:00:53:07" },
];
const WIFI_TOPICS = [["Dispositivos", "phone"], ["Perfis", "users"], ["Vouchers", "ticket"], ["Proteção", "shield"], ["Avisos", "bell"], ["Atividade", "history"]];
const PROFILES = ["Convidado", "Família", "Trabalho"];
const LENGTHS = [["1 hora", 1], ["3 horas", 3], ["12 horas", 12], ["1 dia", 24], ["3 dias", 72], ["1 semana", 168]];
const draft = { profile: 0, hours: 1, credit: 0, count: 1, ready: 30, note: "" };
const CREDITS = [["Sem limite", 0], ["1 GB", 1], ["5 GB", 5], ["20 GB", 20]];
const line = body => `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${body}</svg>`;
Object.assign(ICONS, {
  wifi: line('<path d="M12 20h.01M2 8.8a15 15 0 0 1 20 0M5 12.9a10 10 0 0 1 14 0M8.5 16.4a5 5 0 0 1 7 0"/>'), chart: line('<path d="M3 3v18h18M8 17v-5M13 17V8M18 17v-8"/>'),
  window: line('<rect x="2" y="4" width="20" height="16" rx="2"/><path d="M2 9h20M6 6.5h.01M9 6.5h.01"/>'), ticket: line('<path d="M3 7a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v3a2 2 0 0 0 0 4v3a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-3a2 2 0 0 0 0-4zM14 5v14" stroke-dasharray="none"/>'),
  pause: line('<path d="M8 5v14M16 5v14"/>'), play: line('<path d="M7 4v16l13-8z"/>'), ban: line('<circle cx="12" cy="12" r="9"/><path d="m5.7 5.7 12.6 12.6"/>'), minus: line('<path d="M5 12h14"/>'), moon: line('<path d="M20 14.5A8.5 8.5 0 0 1 9.5 4a8.5 8.5 0 1 0 10.5 10.5z"/>'),
});
// Já aprovadas: entram tal como estão.
const KEPT = { "Ligados": "Fica a página de um nó já aprovada: D, com o Acordo G", "Utilizadores remotos": "Fica a proposta C já aprovada", "Pastas": "Fica o explorador F já aprovado", "Ficheiros": "Ficam os links públicos já aprovados" };
