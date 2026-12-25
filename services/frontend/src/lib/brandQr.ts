import QRCode from "qrcode";

const EYE = 7;
const n = (value: number) => Number(value.toFixed(3));

export interface BrandQrShape {
  size: number;
  /** Módulos ligados entre si, com as pontas arredondadas. */
  modules: string;
  /** Canto superior esquerdo de cada um dos três olhos. */
  eyes: [number, number][];
  /** Lado do espaço livre ao centro, para o símbolo. */
  hole: number;
}

// Desenha o QR em módulos arredondados. Correção M (recupera 15 %; o símbolo tapa
// cerca de 5 %): com menos módulos, e maiores, lê-se melhor do que com a Q quando a
// câmara queima a imagem de um ecrã escuro.
export function brandQrShape(value: string): BrandQrShape {
  const { modules } = QRCode.create(value, { errorCorrectionLevel: "M" });
  const size = modules.size;
  const hole = Math.floor((size * 0.2) / 2) * 2 + 1;
  const from = (size - hole) / 2;
  const inEye = (row: number, col: number) => (row < EYE && (col < EYE || col >= size - EYE)) || (row >= size - EYE && col < EYE);
  const inHole = (row: number, col: number) => row >= from && row < from + hole && col >= from && col < from + hole;
  const dark = (row: number, col: number) =>
    row >= 0 && col >= 0 && row < size && col < size && !inEye(row, col) && !inHole(row, col) && Boolean(modules.get(row, col));

  let path = "";
  for (let row = 0; row < size; row++) {
    for (let col = 0; col < size; col++) if (dark(row, col)) path += modulePath(row, col, dark);
  }
  return { size, modules: path, eyes: [[0, 0], [size - EYE, 0], [0, size - EYE]], hole };
}

// Um canto só é redondo quando não há vizinho de nenhum dos dois lados.
function modulePath(row: number, col: number, dark: (row: number, col: number) => boolean) {
  const [up, down, left, right] = [dark(row - 1, col), dark(row + 1, col), dark(row, col - 1), dark(row, col + 1)];
  const radius = (first: boolean, second: boolean) => (first || second ? 0 : 0.45);
  const [tl, tr, br, bl] = [radius(up, left), radius(up, right), radius(down, right), radius(down, left)];
  const arc = (r: number, x: number, y: number) => (r ? `a${r} ${r} 0 0 1 ${x} ${y}` : "");
  return (
    `M${n(col + tl)} ${row}h${n(1 - tl - tr)}${arc(tr, tr, tr)}v${n(1 - tr - br)}${arc(br, -br, br)}` +
    `h${n(-(1 - br - bl))}${arc(bl, -bl, -bl)}v${n(-(1 - bl - tl))}${arc(tl, tl, -tl)}z`
  );
}
