// Dados inventados. «Sala» é quem controla, com Linux; «Escritório» é o Windows que se quer controlar.
const LETTER = document.title.split(" ")[1].toLowerCase(), HERE = "Escritório", THERE = "Sala";
const ITEMS = {
  uac: { icon: "shield", name: "Responder a pedidos de administrador (UAC)", note: "Vê o pedido na projeção e carrega em «Sim» ou «Não».", risk: `Quem controlar ${THERE} pode tornar-se administrador deste computador.` },
  pin: { icon: "lock", name: "Desbloquear o ecrã com o PIN", note: "O PIN escreve-se em Sala. Só na rede local, 3 tentativas por bloqueio.", risk: `Quem controlar ${THERE} e souber o PIN pode abrir este computador.` },
};
// step: idle, asked (Sala pediu), window (janela do Windows aberta), linked (o código bateu certo, falta a palavra), done.
// want: o que se escolheu; given: o que está autorizado.
const none = () => ({ uac: false, pin: false, scope: "local" });
let S, code = "", tries = 3, bad = "", off = false, blocked = false, paused = false;
const fresh = () => String(Math.floor(Math.random() * 1e8)).padStart(8, "0");
const any = set => set.uac || set.pin;
const reset = (step, given = none()) => { S = { step, want: { ...given }, given, word: any(given) ? "girassol" : "" }; code = fresh(); tries = 3; bad = ""; off = blocked = paused = false; };
const SCENES = {
  inicio: ["Por autorizar", () => reset("idle")],
  pedido: ["Pedido feito", () => reset("asked")],
  codigo: ["Código", () => { reset("window"); S.want.uac = true; }],
  feito: ["Só o UAC", () => reset("done", { uac: true, pin: false, scope: "local" })],
  ambos: ["UAC e PIN", () => reset("done", { uac: true, pin: true, scope: "internet" })],
  parado: ["6 PIN errados", () => { reset("done", { uac: true, pin: true, scope: "local" }); blocked = true; }],
  semrede: ["Sem ligação", () => { reset("done", { uac: true, pin: false, scope: "local" }); off = true; }],
};
let scene = "inicio"; SCENES.inicio[1]();
