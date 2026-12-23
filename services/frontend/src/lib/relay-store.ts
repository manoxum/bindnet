// Guarda, no IndexedDB do browser, as partilhas feitas com handles da File
// System Access API (os handles são clonáveis e apontam para o disco, sem copiar
// os ficheiros). Assim as partilhas sobrevivem a recarregar ou fechar a página.
import type { FsDirHandle, FsFileHandle } from "@/lib/fs-handles";

export interface StoredShare {
  id: string;
  token: string;
  name: string;
  kind: "file" | "folder";
  createdAt: number;
  /** Pasta partilhada: a raiz; os caminhos das entradas começam pelo nome dela. */
  root?: FsDirHandle;
  entries: { path: string; size: number; handle?: FsFileHandle }[];
}

const DB = "bindnet-relay";
const STORE = "shares";

function open(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open(DB, 1);
    request.onupgradeneeded = () => request.result.createObjectStore(STORE, { keyPath: "id" });
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error);
  });
}

async function run<T>(mode: IDBTransactionMode, work: (store: IDBObjectStore) => IDBRequest<T>): Promise<T> {
  const db = await open();
  return new Promise((resolve, reject) => {
    const request = work(db.transaction(STORE, mode).objectStore(STORE));
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error);
  }).finally(() => db.close()) as Promise<T>;
}

export const saveShare = (share: StoredShare) => run("readwrite", (store) => store.put(share)).then(() => undefined);
export const deleteShare = (id: string) => run("readwrite", (store) => store.delete(id)).then(() => undefined);
export const loadShares = () => run<StoredShare[]>("readonly", (store) => store.getAll());
