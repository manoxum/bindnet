// Tipos mínimos da File System Access API (ainda fora do lib.dom do TypeScript).
export interface FsPermissionOptions {
  mode?: "read";
}
export interface FsHandle {
  kind: "file" | "directory";
  name: string;
  queryPermission?(options?: FsPermissionOptions): Promise<PermissionState>;
  requestPermission?(options?: FsPermissionOptions): Promise<PermissionState>;
}
export interface FsFileHandle extends FsHandle {
  kind: "file";
  getFile(): Promise<File>;
}
export interface FsDirHandle extends FsHandle {
  kind: "directory";
  entries(): AsyncIterable<[string, FsFileHandle | FsDirHandle]>;
  getFileHandle(name: string): Promise<FsFileHandle>;
  getDirectoryHandle(name: string): Promise<FsDirHandle>;
}

// Abre um ficheiro por caminho relativo (a/b/c.txt) dentro de uma pasta partilhada.
export async function openInDirectory(root: FsDirHandle, relative: string): Promise<File> {
  const parts = relative.split("/").filter(Boolean);
  let dir = root;
  for (const part of parts.slice(0, -1)) dir = await dir.getDirectoryHandle(part);
  return (await dir.getFileHandle(parts[parts.length - 1])).getFile();
}
