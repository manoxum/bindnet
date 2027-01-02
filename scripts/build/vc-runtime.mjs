// Tira do vc_redist.x64.exe da Microsoft os três ficheiros que o PostgreSQL usa, em vez de levar o instalador inteiro
// (25 MB). O instalador traz ficheiros .cab dentro; cada um sai com o SHA-256 fixado, e a assinatura da Microsoft fica.
// Uso: node vc-runtime.mjs <vc_redist.x64.exe> <pasta de saída>; fora do Windows precisa do bsdtar (libarchive).
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { copyFileSync, existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

// Ao mudar o VC_SHA dos guiões, estes mudam também.
const FILES = {
  "msvcp140.dll": "0f885b509a685d2bbfa652fed26b5fb31d88fbdab0a978c641d1c7b8aa460aa9",
  "vcruntime140.dll": "d5e4d9a3e835fa679450145d6a7d94e36573a509317111904d9b3712c30d9066",
  "vcruntime140_1.dll": "1f2d41c4aa5db0bc33ebf7b66d72943a817d7ce6cbe880502a9403823633093f",
};
const [installer, output] = process.argv.slice(2);
if (!output) throw new Error("uso: vc-runtime.mjs <vc_redist.x64.exe> <saída>");
const tar = process.platform === "win32" ? join(process.env.SystemRoot, "System32", "tar.exe") : "bsdtar";
const digest = (file) => createHash("sha256").update(readFileSync(file)).digest("hex");
const ready = (folder, suffix = "") =>
  Object.entries(FILES).every(([name, sum]) => existsSync(join(folder, name + suffix)) && digest(join(folder, name + suffix)) === sum);

// open <cab> <pasta>: extrai e devolve os ficheiros que também são .cab.
function open(cab, folder) {
  mkdirSync(folder);
  execFileSync(tar, ["-xf", cab, "-C", folder]);
  return readdirSync(folder).map((name) => join(folder, name)).filter((file) => readFileSync(file).subarray(0, 4).equals(Buffer.from("MSCF")));
}

function extract(work) {
  const data = readFileSync(installer);
  for (let at = 0, count = 0; (at = data.indexOf("MSCF\0\0\0\0", at, "latin1")) >= 0; at += 4, count++) {
    const end = at + data.readUInt32LE(at + 8);
    if (end > data.length) continue;
    const cab = join(work, `${count}.cab`);
    writeFileSync(cab, data.subarray(at, end));
    for (const inner of open(cab, join(work, `${count}`))) {
      const folder = `${inner}-files`;
      open(inner, folder);
      if (ready(folder, "_amd64")) return folder;
    }
  }
  throw new Error("[vc-runtime] os ficheiros esperados não estão no instalador da Microsoft");
}

if (!ready(output)) {
  const work = mkdtempSync(join(tmpdir(), "vc-runtime-"));
  try {
    const folder = extract(work);
    mkdirSync(output, { recursive: true });
    for (const name of Object.keys(FILES)) copyFileSync(join(folder, `${name}_amd64`), join(output, name));
  } finally {
    rmSync(work, { recursive: true, force: true });
  }
}
console.log(`[vc-runtime] ${Object.keys(FILES).join(", ")}`);
