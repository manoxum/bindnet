// Quem já pode entrar aqui, e quem entra sem esperar por ninguém. Usado pelas propostas E, F e G da página de um nó.
S.entries = [
  { key: "control", icon: "mouse", name: "Controla este computador", short: "Controla", detail: "Rato, teclado, ecrã e som", live: true, copy: true },
  { key: "display", icon: "extend", name: "Projeta neste computador", short: "Projeta", detail: "Usa um monitor daqui", live: false },
];
S.users = [{ name: "Rita", note: "PIN e senha · com ecrã e som" }, { name: "Oficina", note: "Só PIN · só ver o ecrã" }];
const WAYS = [["zap", "Internet direta"], ["net", "Rede local"], ["usb", "USB"], ["bt", "Bluetooth"]];
const ways = () => `<span class="ways" title="Pode entrar por: ${WAYS.map(w => w[1]).join(", ")}">${WAYS.map(w => ic(w[0])).join("")}</span>`;
const now = e => e.live ? '<span class="live-tag"><i></i>agora</span>' : "";
const until = '<span class="until small dim">Enquanto durar o emparelhamento</span>';
const copying = e => "copy" in e ? `<label class="copying small"><span>Copiar e colar ficheiros</span>${sw("copying", e.copy, "Copiar e colar ficheiros", `data-key="${e.key}"`)}</label>` : "";
const leave = e => btn("leave", "Encerrar", "", "sm danger", `data-key="${e.key}" aria-label="Encerrar: ${e.name}"`);
const entry = e => `<div class="entry"><div class="row"><span class="tile ok">${ic(e.icon)}</span><div class="grow"><div class="row name">${e.name}${now(e)}</div><div class="small dim">${e.detail}</div></div>${leave(e)}</div><div class="under">${ways()}${until}${copying(e)}</div></div>`;

// As duas linhas de «sem esperar», uma em cada sentido. Poucas opções: abrem por baixo.
const alone = {
  mine: () => `<p class="small dim">Com o utilizador e o PIN que ele lhe deu, entra mesmo sem ninguém lá para aceitar.</p><div class="enterform"><input class="field" aria-label="Utilizador" placeholder="Utilizador"><input class="field" type="password" inputmode="numeric" aria-label="PIN ou senha" placeholder="PIN ou senha">${btn("enter", "Entrar", "", "sm main")}</div>`,
  his: () => S.users.length ? `<ul class="list">${S.users.map(u => `<li><span class="tile">${ic("users")}</span><span class="grow"><span>${u.name}</span><span class="small dim cut">${u.note}</span></span></li>`).join("")}</ul>` : '<p class="small dim">Cada pedido é aprovado aqui.</p>',
};
const aloneThere = () => item("alone:mine", "key", "Entrar sem esperar por ele", "Com um utilizador remoto que ele lhe deu");
const aloneHere = () => item("alone:his", "key", "Entrar sem esperar por si", S.users.length ? `${plural(S.users.length, "utilizador remoto entra", "utilizadores remotos entram")} daqui deste nó`.replace("daqui deste nó", `a partir do ${S.name}`) : "Nenhum: cada pedido é aprovado aqui", btn("users", "Gerir", "", "sm"), 'style="background:hsl(var(--primary) / .14);color:hsl(var(--primary))"');

P.entries = () => S.entries.map(entry).join("");
const showEntries = () => { part("entries"); part("groups"); $$("[data-when-entries]").forEach(x => { x.hidden = !S.entries.length; }); };
const ENTRY_ACTS = {
  copying: b => { const e = S.entries.find(x => x.key === b.dataset.key); e.copy = !e.copy; b.setAttribute("aria-checked", e.copy); say(e.copy ? "Já pode copiar e colar ficheiros" : "Deixou de copiar e colar ficheiros"); },
  leave: b => { const e = S.entries.find(x => x.key === b.dataset.key); ask(`Encerrar «${e.name}»?`, "Para já, dos dois lados. Para voltar, é preciso novo acordo.", "Encerrar", () => { S.entries = S.entries.filter(x => x !== e); showEntries(); say("Acordo encerrado"); }); },
  enter: () => say(`A entrar no ${S.name}…`),
};
