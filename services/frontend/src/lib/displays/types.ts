// Formas das sessões por nó e do que o programa de computador conta.

/** Sentido visto deste computador: send = eu controlo, receive = controla-me. */
export type ControlMode = "send" | "receive" | "both";
export type ControlState = "none" | "planned" | "pending_out" | "pending_in" | "active" | "declined" | "ended";
export type Side = "left" | "right" | "top" | "bottom";
/** "" = ainda sem borda. */
export type Edge = Side | "";
/** control = rato e teclado; display = monitor extra, sem controlar. */
export type SessionKind = "control" | "display";

export interface ControlTerms {
  mode: ControlMode;
  /** 0 = enquanto durar o emparelhamento. */
  minutes: number;
  screen: boolean;
}

/** Célula na grelha, com o monitor principal deste computador em (0, 0). */
export interface Cell {
  x: number;
  y: number;
}

export interface Monitor {
  name: string;
  x: number;
  y: number;
  width: number;
  height: number;
  primary?: boolean;
}

/** Célula de cada monitor, pelo nome que o sistema lhe dá. */
export type ScreenCells = Record<string, Cell>;

/** O que quem controla muda quando quiser; o PUT leva sempre tudo. */
export interface ControlLayout {
  enabled: boolean;
  side: Edge;
  position: number;
  /** Célula na grelha, com este computador em (0, 0); (0, 0) = sem célula. */
  x: number;
  y: number;
  clipboard: boolean;
  /** Monitores do nó em células próprias; vazio = juntos em x, y. */
  screens?: ScreenCells;
  adbSerial: string;
  /** Percentagem do movimento do ponteiro; 0 = automática. */
  pointerSpeed: number;
}

export interface ControlNode extends ControlTerms, ControlLayout {
  id: string;
  name: string;
  mobile: boolean;
  state: ControlState;
  expiresAt?: string;
  /** Este nó tem senha para controlar este computador; com ela também vê o ecrã. */
  password: boolean;
  passwordScreen: boolean;
  /** Senha central ligada a este nó; "" com `password` = senha antiga só dele. */
  passwordId?: string;
}

export interface AgentLink {
  name?: string;
  kind?: "network" | "bluetooth" | "usb";
  latencyMs?: number;
  use?: "control" | "files" | "idle";
}

export interface AgentNodeStatus {
  connected?: boolean;
  controlling?: boolean;
  controlled?: boolean;
  width?: number;
  height?: number;
  problem?: string;
  links?: AgentLink[] | null;
  screens?: Monitor[] | null;
}

export interface AgentStatus {
  host?: string;
  os?: string;
  width?: number;
  height?: number;
  problem?: string;
  screens?: Monitor[] | null;
  adbDevices?: Array<{ serial: string; model?: string }> | null;
  nodes?: Record<string, AgentNodeStatus> | null;
}

export interface RemoteControl {
  nodes: ControlNode[];
  /** null = o programa de computador não está aberto. */
  agent: AgentStatus | null;
  /** Disposição dos monitores deste computador (só vem no controle remoto). */
  screens?: ScreenCells;
}

export interface LayoutChange {
  id: string;
  layout: ControlLayout;
}
