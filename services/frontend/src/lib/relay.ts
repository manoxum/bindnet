// Cliente do relay de ficheiros: o ficheiro NUNCA sai deste dispositivo. O
// backend abre um canal SSE com esta aba e, quando alguém abre o link,
// pede-lhe o intervalo de bytes necessário; a aba lê-o do disco e envia-o
// em blocos (cada bloco só segue depois do anterior ter chegado ao cliente
// que descarrega, o que dá contrapressão natural).
//
// Persistência: partilhas feitas com handles da File System Access API ficam
// guardadas no IndexedDB (relay-store). Ao recarregar a página, ou ao voltar a
// abri-la, são retomadas com o mesmo link (o backend aceita o id e o token
// guardados). Partilhas sem handle (ficheiros colados, browsers sem a API)
// são temporárias: só existem enquanto a aba estiver aberta.
import { api, ApiError } from "@/lib/api";
import { openInDirectory, type FsDirHandle, type FsFileHandle } from "@/lib/fs-handles";
import { deleteShare, loadShares, saveShare, type StoredShare } from "@/lib/relay-store";

// Uma entrada partilhada. `open` devolve o File no momento do pedido (com
// handles isto lê o disco na hora, sem upload nem cópia prévia); `size` é o
// tamanho anunciado ao registar a partilha.
export interface RelayEntryInput {
  path: string;
  size: number;
  open: () => Promise<File>;
  handle?: FsFileHandle;
}

export interface RelayShare {
  id: string;
  token: string;
  name: string;
  kind: "file" | "folder";
  sizeBytes: number;
  items: number;
  clientId: string;
  downloads: number;
  active: number;
  online: boolean;
  publicLink: boolean;
  publicUrl?: string;
  createdAt: string;
}

interface PullEvent {
  type: "pull";
  transfer: string;
  share: string;
  entry: number;
  start: number;
  end: number;
}

const CHUNK = 1024 * 1024;
const MAX_PARALLEL_PULLS = 4;
const RESUME_EVERY_MS = 8_000;

// Identifica esta carga da página. Um reload gera outro id e retoma as
// partilhas guardadas; o backend só as entrega se a aba anterior já saiu.
export const RELAY_CLIENT_ID = crypto.randomUUID();

interface Local {
  entries: RelayEntryInput[];
  persisted: boolean;
}

const local = new Map<string, Local>();
// Guardadas, mas o browser pede permissão (precisa de um clique do utilizador).
const waiting = new Map<string, StoredShare>();
let source: EventSource | null = null;
let running = 0;
const queue: PullEvent[] = [];

// Estado observável (useRelayLocal) para a interface refletir retoma/permissões.
let version = 0;
const listeners = new Set<() => void>();
const bump = () => {
  version += 1;
  listeners.forEach((listener) => listener());
};
export const subscribeRelay = (listener: () => void) => {
  listeners.add(listener);
  return () => listeners.delete(listener);
};
export const relayVersion = () => version;
export const isLocalShare = (id: string) => local.has(id);
export const isPersistedShare = (id: string) => local.get(id)?.persisted ?? waiting.has(id);
export const needsPermission = (id: string) => waiting.has(id);

function connect() {
  if (source) return;
  source = new EventSource(`/api/files/relay/events?client=${RELAY_CLIENT_ID}`, { withCredentials: true });
  source.onmessage = (message) => {
    try {
      queue.push(JSON.parse(message.data) as PullEvent);
      drain();
    } catch {
      /* evento inválido: ignorar */
    }
  };
}

function drain() {
  while (running < MAX_PARALLEL_PULLS && queue.length > 0) {
    const event = queue.shift()!;
    running += 1;
    void servePull(event).finally(() => {
      running -= 1;
      drain();
    });
  }
}

async function servePull(event: PullEvent) {
  const entry = local.get(event.share)?.entries[event.entry];
  if (!entry) return;
  try {
    const file = await entry.open();
    // O ficheiro mudou no disco desde que foi partilhado: não enviar bytes que
    // não batem com o tamanho anunciado (o backend cancela por tempo esgotado).
    if (file.size !== entry.size) return;
    for (let offset = event.start; offset < event.end; offset += CHUNK) {
      const body = await file.slice(offset, Math.min(offset + CHUNK, event.end)).arrayBuffer();
      const response = await fetch(`/api/files/relay/transfers/${event.transfer}?offset=${offset}`, {
        method: "PUT",
        credentials: "include",
        body,
      });
      // 410: quem descarregava desistiu (ou a partilha foi retirada).
      if (!response.ok) return;
    }
  } catch {
    /* rede em baixo ou ficheiro movido: o backend cancela por tempo esgotado */
  }
}

const describe = (entries: RelayEntryInput[]) => entries.map((entry) => ({ path: entry.path, size: entry.size }));

// Partilha guardável: um ficheiro com handle, ou uma pasta com a raiz.
function toStored(share: RelayShare, entries: RelayEntryInput[], root?: FsDirHandle): StoredShare | null {
  if (share.kind === "folder") {
    return root ? { id: share.id, token: share.token, name: share.name, kind: "folder", createdAt: Date.now(), root, entries: describe(entries) } : null;
  }
  const handle = entries[0]?.handle;
  return handle ? { id: share.id, token: share.token, name: share.name, kind: "file", createdAt: Date.now(), entries: [{ ...describe(entries)[0], handle }] } : null;
}

export async function startShare(name: string, kind: "file" | "folder", entries: RelayEntryInput[], root?: FsDirHandle): Promise<RelayShare> {
  connect();
  const share = await api.post<RelayShare>("/files/relay/shares", { clientId: RELAY_CLIENT_ID, name, kind, entries: describe(entries) });
  const stored = toStored(share, entries, root);
  if (stored) {
    try {
      await saveShare(stored);
    } catch {
      /* IndexedDB indisponível (modo privado): fica temporária */
    }
  }
  local.set(share.id, { entries, persisted: stored !== null });
  bump();
  return share;
}

export async function stopShare(id: string) {
  local.delete(id);
  waiting.delete(id);
  bump();
  await deleteShare(id).catch(() => undefined);
  await api.del(`/files/relay/shares/${id}`);
}

// Reconstrói as entradas de uma partilha guardada a partir dos handles.
function entriesOf(stored: StoredShare): RelayEntryInput[] {
  if (stored.kind === "file") {
    const handle = stored.entries[0].handle!;
    return [{ path: stored.entries[0].path, size: stored.entries[0].size, open: () => handle.getFile(), handle }];
  }
  const root = stored.root!;
  // Os caminhos guardados começam pelo nome da pasta; dentro da raiz são relativos a ela.
  return stored.entries.map((entry) => ({ path: entry.path, size: entry.size, open: () => openInDirectory(root, entry.path.split("/").slice(1).join("/")) }));
}

async function readable(stored: StoredShare, interactive: boolean): Promise<boolean> {
  const handles = stored.kind === "folder" ? [stored.root!] : [stored.entries[0].handle!];
  for (const handle of handles) {
    if (!handle.queryPermission) return true;
    let state = await handle.queryPermission({ mode: "read" });
    if (state !== "granted" && interactive && handle.requestPermission) state = await handle.requestPermission({ mode: "read" });
    if (state !== "granted") return false;
  }
  return true;
}

// Retoma uma partilha guardada. interactive=true só num clique do utilizador
// (é quando o browser deixa pedir a permissão de leitura).
async function adopt(stored: StoredShare, interactive: boolean) {
  if (!(await readable(stored, interactive))) {
    if (!waiting.has(stored.id)) {
      waiting.set(stored.id, stored);
      bump();
    }
    return;
  }
  try {
    await api.post("/files/relay/shares", {
      clientId: RELAY_CLIENT_ID,
      id: stored.id,
      token: stored.token,
      name: stored.name,
      kind: stored.kind,
      entries: stored.entries.map((entry) => ({ path: entry.path, size: entry.size })),
    });
    connect();
    local.set(stored.id, { entries: entriesOf(stored), persisted: true });
    waiting.delete(stored.id);
    bump();
  } catch (error) {
    // 410: foi retirada de propósito (noutro browser): esquecer. 409: outra aba
    // serve-a agora; tenta-se de novo no próximo ciclo.
    if (error instanceof ApiError && error.status === 410) {
      await deleteShare(stored.id).catch(() => undefined);
      waiting.delete(stored.id);
      bump();
    }
  }
}

// Pede a permissão de leitura de uma partilha guardada (botão «Permitir»).
export async function grantShare(id: string) {
  const stored = waiting.get(id);
  if (stored) await adopt(stored, true);
}

async function resume() {
  let stored: StoredShare[] = [];
  try {
    stored = await loadShares();
  } catch {
    return;
  }
  for (const record of stored) {
    if (!local.has(record.id)) await adopt(record, false);
  }
  // O backend pode ter reiniciado e perdido as partilhas em memória: repor as que esta aba serve.
  try {
    const known = new Set((await api.get<RelayShare[]>("/files/relay/shares")).map((share) => share.id));
    for (const record of stored) {
      if (local.has(record.id) && !known.has(record.id)) {
        local.delete(record.id);
        await adopt(record, false);
      }
    }
  } catch {
    /* sem rede: tenta no próximo ciclo */
  }
}

let started = false;
// startRelay liga a retoma das partilhas guardadas; chamado uma vez com o painel aberto.
export function startRelay() {
  if (started) return;
  started = true;
  void resume();
  window.setInterval(() => void resume(), RESUME_EVERY_MS);
}
