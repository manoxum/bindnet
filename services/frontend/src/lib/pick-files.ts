// Recolhe ficheiros e pastas de arrastar-e-largar, de colar (Ctrl+V) e dos
// seletores nativos, e agrupa-os em «rascunhos» de partilha: cada ficheiro
// solto é uma partilha, cada pasta é uma partilha com os seus ficheiros.
import { openInDirectory, type FsDirHandle, type FsFileHandle } from "@/lib/fs-handles";
import type { RelayEntryInput } from "@/lib/relay";

export interface ShareDraft {
  name: string;
  kind: "file" | "folder";
  entries: RelayEntryInput[];
  /** Pasta partilhada por handle: permite guardar a partilha e retomá-la depois de recarregar. */
  root?: FsDirHandle;
}

export const MAX_FOLDER_FILES = 5000;

const inMemory = (path: string, file: File): RelayEntryInput => ({ path, size: file.size, open: async () => file });
const fileDraft = (file: File): ShareDraft => ({ name: file.name, kind: "file", entries: [inMemory(file.name, file)] });

function readBatch(reader: FileSystemDirectoryReader): Promise<FileSystemEntry[]> {
  return new Promise((resolve, reject) => reader.readEntries(resolve, reject));
}

function fileOf(entry: FileSystemFileEntry): Promise<File> {
  return new Promise((resolve, reject) => entry.file(resolve, reject));
}

async function walk(entry: FileSystemEntry, out: RelayEntryInput[]) {
  if (out.length > MAX_FOLDER_FILES) return;
  if (entry.isFile) {
    // fullPath começa por "/": o caminho no zip é relativo à pasta largada.
    out.push(inMemory(entry.fullPath.replace(/^\/+/, ""), await fileOf(entry as FileSystemFileEntry)));
    return;
  }
  const reader = (entry as FileSystemDirectoryEntry).createReader();
  // readEntries devolve lotes (≈100); repetir até vir vazio.
  for (let batch = await readBatch(reader); batch.length > 0; batch = await readBatch(reader)) {
    for (const child of batch) await walk(child, out);
  }
}

// Os DataTransferItem só são válidos durante o evento: recolher tudo
// sincronamente antes do primeiro await.
export async function draftsFromDataTransfer(data: DataTransfer): Promise<ShareDraft[]> {
  const items = Array.from(data.items ?? [])
    .filter((item) => item.kind === "file")
    .map((item) => ({
      entry: item.webkitGetAsEntry?.() ?? null,
      file: item.getAsFile(),
      // Chromium: o handle permite guardar a partilha e retomá-la depois de recarregar.
      handle: (item as DataTransferItem & { getAsFileSystemHandle?: () => Promise<FsFileHandle | FsDirHandle | null> }).getAsFileSystemHandle?.().catch(() => null) ?? Promise.resolve(null),
    }));
  if (items.length === 0) return Array.from(data.files ?? []).map(fileDraft);
  const drafts: ShareDraft[] = [];
  for (const { entry, file, handle: pending } of items) {
    const handle = await pending;
    if (handle?.kind === "directory") {
      const entries: RelayEntryInput[] = [];
      await walkHandle(handle as FsDirHandle, `${handle.name}/`, entries);
      if (entries.length > 0) drafts.push({ name: handle.name, kind: "folder", entries, root: handle as FsDirHandle });
    } else if (handle?.kind === "file") {
      drafts.push(await fileHandleDraft(handle as FsFileHandle));
    } else if (entry?.isDirectory) {
      const entries: RelayEntryInput[] = [];
      await walk(entry, entries);
      if (entries.length > 0) drafts.push({ name: entry.name, kind: "folder", entries });
    } else if (file) {
      drafts.push(fileDraft(file));
    }
  }
  return drafts;
}

// Seletor de pasta (<input webkitdirectory>): webkitRelativePath = "pasta/sub/ficheiro".
export function draftsFromFileList(list: FileList | null, asFolder: boolean): ShareDraft[] {
  const files = Array.from(list ?? []);
  if (!asFolder) return files.map(fileDraft);
  const folders = new Map<string, RelayEntryInput[]>();
  for (const file of files) {
    const path = file.webkitRelativePath || file.name;
    const top = path.split("/")[0];
    folders.set(top, [...(folders.get(top) ?? []), inMemory(path, file)]);
  }
  return Array.from(folders, ([name, entries]) => ({ name, kind: "folder" as const, entries }));
}

export function draftsFromClipboard(event: ClipboardEvent): ShareDraft[] {
  return Array.from(event.clipboardData?.files ?? []).map((file) => {
    // Imagens coladas chegam todas como «image.png»: dar-lhes um nome único.
    const generic = /^image\.(png|jpe?g|gif|webp)$/i.test(file.name);
    if (!generic) return fileDraft(file);
    const named = new File([file], `captura-${new Date().toISOString().replace(/[:.]/g, "-")}${file.name.slice(file.name.lastIndexOf("."))}`, { type: file.type });
    return fileDraft(named);
  });
}

// File System Access API (Chromium): em vez do <input webkitdirectory>, que o
// Chrome trata como upload («Upload N files to this site?»), pede-se só
// permissão de leitura. Os ficheiros não são lidos agora: cada um abre-se pelo
// handle quando alguém o pede, e reflete o que está no disco nesse momento.
// Os handles também se guardam (relay-store), por isso a partilha sobrevive a
// recarregar a página.
type PickerWindow = Window & {
  showDirectoryPicker?: (options?: { mode?: "read" }) => Promise<FsDirHandle>;
  showOpenFilePicker?: (options?: { multiple?: boolean }) => Promise<FsFileHandle[]>;
};
const picker = () => window as PickerWindow;

export const canPickByHandle = () => typeof picker().showDirectoryPicker === "function" && window.isSecureContext;

const cancelled = (error: unknown) => error instanceof DOMException && error.name === "AbortError";

async function walkHandle(dir: FsDirHandle, prefix: string, out: RelayEntryInput[]) {
  for await (const [name, handle] of dir.entries()) {
    if (out.length > MAX_FOLDER_FILES) return;
    if (handle.kind === "directory") {
      await walkHandle(handle as FsDirHandle, `${prefix}${name}/`, out);
    } else {
      const file = handle as FsFileHandle;
      const path = `${prefix}${name}`;
      out.push({ path, size: (await file.getFile()).size, open: () => file.getFile(), handle: file });
    }
  }
}

async function fileHandleDraft(handle: FsFileHandle): Promise<ShareDraft> {
  const size = (await handle.getFile()).size;
  return { name: handle.name, kind: "file", entries: [{ path: handle.name, size, open: () => handle.getFile(), handle }] };
}

// null = cancelado pelo utilizador.
export async function pickFolderByHandle(): Promise<ShareDraft[] | null> {
  try {
    const dir = await picker().showDirectoryPicker!({ mode: "read" });
    const entries: RelayEntryInput[] = [];
    await walkHandle(dir, `${dir.name}/`, entries);
    return entries.length > 0 ? [{ name: dir.name, kind: "folder", entries, root: dir }] : [];
  } catch (error) {
    if (cancelled(error)) return null;
    throw error;
  }
}

export async function pickFilesByHandle(): Promise<ShareDraft[] | null> {
  try {
    const handles = await picker().showOpenFilePicker!({ multiple: true });
    return await Promise.all(handles.map(fileHandleDraft));
  } catch (error) {
    if (cancelled(error)) return null;
    throw error;
  }
}

export { openInDirectory };
