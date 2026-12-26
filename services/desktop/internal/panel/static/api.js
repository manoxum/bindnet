import { toast } from "./dom.js";

async function answer(response) {
  const body = await response.json().catch(() => null);
  if (!response.ok) throw new Error(body?.error ?? "A janela perdeu o acesso. Abra-a de novo pelo ícone.");
  return body;
}

export const get = (path) => fetch(`/api/${path}`).then(answer);

export const ask = (action, data = {}) =>
  fetch(`/api/do/${action}`, { method: "POST", headers: { "X-Bindnet": "1" }, body: JSON.stringify(data) }).then(answer);

/** Como ask, mas mostra a falha; devolve se correu bem. */
export async function act(action, data) {
  try {
    await ask(action, data);
    return true;
  } catch (error) {
    toast(error.message);
    return false;
  }
}

export const upload = (file, name, peer) =>
  fetch(`/api/send?${new URLSearchParams({ name, peer: peer.id, peerName: peer.name })}`, { method: "POST", headers: { "X-Bindnet": "1" }, body: file }).then(answer);
