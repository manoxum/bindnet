// Envia um ficheiro como corpo cru (sem multipart) para as rotas de
// partilha: o backend passa-o em fluxo para o disco. XHR em vez de fetch para
// ter progresso de envio.
export const MAX_SHARE_FILE_BYTES = 128 * 1024 * 1024;

export function uploadFile(url: string, file: File, onProgress?: (fraction: number) => void): Promise<void> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    xhr.open("POST", `${url}${url.includes("?") ? "&" : "?"}name=${encodeURIComponent(file.name)}`);
    xhr.withCredentials = true;
    xhr.upload.onprogress = (event) => {
      if (event.lengthComputable) onProgress?.(event.loaded / event.total);
    };
    xhr.onload = () => {
      if (xhr.status >= 200 && xhr.status < 300) resolve();
      else if (xhr.status === 413) reject(new Error("Ficheiro maior que 128 MB."));
      else reject(new Error(xhr.responseText.trim() || `Falha no envio (${xhr.status})`));
    };
    xhr.onerror = () => reject(new Error("Falha de rede no envio."));
    xhr.send(file);
  });
}

export function portalUrl(path: string) {
  return `http://bindnet.local.com${path}`;
}
