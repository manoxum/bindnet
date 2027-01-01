// O que distingue as três propostas.
const TWO = CODE.replace(" ", "<br>");
const screen = (here, note) => `<div class="screen ${(here ? mine() : theirs()) ? "yes" : here ? "" : "ask"}">${disc(here, here)}<strong>${here ? "Este nó" : PEER}</strong><span class="num3">${here ? TWO : "???<br>???"}</span><small>${note}</small></div>`;
const LOOK = {
  a: { comparar: () => `${pair()}${head("O código é igual nos dois?")}${six()}${time()}${decide()}${route()}`, espera: () => `${pair()}${head(`${PEER} ainda não confirmou`, "Confirme também do outro lado.")}${six()}${time()}${wait()}` },
  b: { comparar: () => `${head("Veja o outro ecrã")}<div class="twin">${screen(true, "falta confirmar")}${screen(false, "mostra o mesmo?")}</div>${time()}${decide()}${route()}`, espera: () => `${head(`${PEER} ainda não confirmou`, "Confirme também do outro lado.")}<div class="twin">${screen(true, "confirmado")}${screen(false, "falta confirmar")}</div>${time()}${wait()}` },
  c: { comparar: () => `${pair()}${head(`Que código mostra ${PEER}?`)}<div class="opts">${["428 915", CODE, "482 195"].map(n => `<button data-act="${n === CODE ? "yes" : "no"}">${n}</button>`).join("")}<button class="none" data-act="no">Nenhum destes</button></div>${time()}${route()}`, espera: () => `${pair()}${head(`${PEER} ainda não confirmou`, "Ele tem de escolher este código.")}${six()}${time()}${wait()}` },
}[LETTER];
draw();
