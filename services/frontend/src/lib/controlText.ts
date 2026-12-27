// Textos e estados do controle remoto, comuns à página Ecrãs e aos detalhes do nó.
import type { AgentStatus, ControlMode, ControlNode, ControlTerms, Edge, SessionKind } from "@/lib/remoteControl";

export const edgeLabels: Record<Edge, string> = {
  left: "Esquerda",
  right: "Direita",
  top: "Em cima",
  bottom: "Em baixo",
  "": "Sem borda",
};

const durations: Array<[number, string]> = [
  [15, "15 minutos"],
  [60, "1 hora"],
  [8 * 60, "8 horas"],
  [24 * 60, "1 dia"],
  [30 * 24 * 60, "30 dias"],
  [0, "Enquanto durar o emparelhamento"],
];

export function modeLabel(mode: ControlMode, name: string, kind: SessionKind = "control") {
  if (kind === "display") {
    if (mode === "send") return `Projeto em ${name}`;
    if (mode === "receive") return `${name} projeta aqui`;
    return "Nos dois sentidos";
  }
  if (mode === "send") return `Eu controlo ${name}`;
  if (mode === "receive") return `${name} controla-me`;
  return "Nos dois sentidos";
}

function spanText(minutes: number) {
  if (minutes < 1) return "menos de 1 min";
  if (minutes < 60) return `${Math.floor(minutes)} min`;
  const hours = Math.floor(minutes / 60);
  if (hours >= 48) return `${Math.floor(hours / 24)} dias`;
  const rest = Math.floor(minutes % 60);
  return rest ? `${hours} h ${rest} min` : `${hours} h`;
}

export function durationLabel(minutes: number) {
  return durations.find(([value]) => value === minutes)?.[1] ?? spanText(minutes);
}

/** Validades a oferecer; ao aceitar, só as que não passam do que foi pedido. */
export function durationChoices(asked?: ControlTerms): Array<[number, string]> {
  if (!asked || asked.minutes === 0) return durations;
  const shorter = durations.filter(([value]) => value > 0 && value < asked.minutes);
  return [...shorter, [asked.minutes, durationLabel(asked.minutes)]];
}

export function remainingText(expiresAt: string | undefined, now: number) {
  if (!expiresAt) return "Enquanto durar o emparelhamento";
  return `Termina em ${spanText((new Date(expiresAt).getTime() - now) / 60000)}`;
}

export type ControlTone = "off" | "waiting" | "on" | "active" | "problem";

/** Estado real de um acordo ativo: o que o programa de computador está a ver. */
export function liveStatus(node: ControlNode, agent: AgentStatus | null): { text: string; tone: ControlTone } {
  const live = agent?.nodes?.[node.id];
  if (live?.controlled) return { text: "a controlar este computador", tone: "active" };
  if (node.mode !== "receive" && !node.enabled) return { text: "desligado", tone: "off" };
  if (!agent) return { text: "programa fechado", tone: "waiting" };
  if (live?.problem) return { text: "com problema", tone: "problem" };
  if (live?.controlling) return { text: "a controlar", tone: "active" };
  if (live?.connected) return { text: "ligado", tone: "on" };
  return { text: node.mobile ? "à espera do celular" : "à espera do outro computador", tone: "waiting" };
}
