// Peças comuns. Os textos vêm de outros nós: entram sempre como texto, nunca como HTML.
const PATHS = {
  requests: "M16 19v-1a4 4 0 0 0-4-4H7a4 4 0 0 0-4 4v1M9.5 11a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7M17 11l2 2 3-4",
  send: "M12 16V4M7 9l5-5 5 5M4 16v3a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-3",
  receive: "M12 4v12M7 11l5 5 5-5M4 16v3a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-3",
  service: "M12 3v9M6.3 6.8a8 8 0 1 0 11.4 0",
  computer: "M4 5h16v11H4zM9 20h6M12 16v4", phone: "M7 3h10v18H7zM11 18h2",
  link: "M10 14a4 4 0 0 0 5.7 0l3-3A4 4 0 0 0 13 5.300l-1 1M14 10a4 4 0 0 0-5.700 0l-3 3A4 4 0 0 0 11 18.700l1-1",
  check: "M5 12.500l4.500 4.500L19 7.500", close: "M6 6l12 12M18 6L6 18", trash: "M5 7h14M10 11v6M14 11v6M7 7l1 13h8l1-13M9 7V4h6v3",
  display: "M3 5h12v9H3zM15 9h6v10h-7v-5M9 14v4M6 18h6",
  folder: "M3 6h6l2 2h10v11H3z", pairing: "M8 12h8M9 7H7a5 5 0 0 0 0 10h2M15 7h2a5 5 0 0 1 0 10h-2",
  ssh: "M4 5h16v14H4zM8 10l2.500 2L8 14M13 15h3", control: "M4 4h16v11H4zM9 20h6M12 15v5", vpn: "M12 3l7 3v5c0 5-3 8-7 10-4-2-7-5-7-10V6z", file: "M6 3h8l4 4v14H6zM14 3v4h4",
};

export function icon(name) {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("class", "icon");
  svg.setAttribute("viewBox", "0 0 24 24");
  svg.setAttribute("aria-hidden", "true");
  const path = document.createElementNS(svg.namespaceURI, "path");
  path.setAttribute("d", PATHS[name]);
  svg.append(path);
  return svg;
}

export function el(tag, properties = {}, ...children) {
  const node = document.createElement(tag);
  for (const [key, value] of Object.entries(properties)) {
    if (key.startsWith("on")) node.addEventListener(key.slice(2), value);
    else if (key in node && key !== "list") node[key] = value;
    else node.setAttribute(key, value);
  }
  node.append(...children.flat().filter((child) => child !== null && child !== undefined && child !== false));
  return node;
}

export function button(text, onclick, className = "", properties = {}) {
  return el("button", { type: "button", className, onclick, ...properties }, text);
}

export const iconButton = (name, title, onclick) => button(icon(name), onclick, "plain", { title, ariaLabel: title });

export function item(name, detail, lead, ...trail) {
  return el("div", { className: "item" }, lead && icon(lead),
    el("div", { className: "text" }, el("div", { className: "name", title: name }, name), detail && el("small", {}, detail)), ...trail);
}

export function section(title, rows, action) {
  return el("section", {}, el("div", { className: "head" }, el("h2", {}, title), action), el("div", { className: "list" }, rows));
}

export const empty = (name, title, text) => el("div", { className: "empty" }, icon(name), el("h3", {}, title), el("p", {}, text));

export function size(count) {
  const units = ["B", "KB", "MB", "GB"];
  let unit = 0;
  while (count >= 1024 && unit < units.length - 1) { count /= 1024; unit++; }
  return `${count.toLocaleString("pt", { maximumFractionDigits: unit ? 1 : 0 })} ${units[unit]}`;
}

let timer;
export function toast(text) {
  const box = document.getElementById("toast");
  box.textContent = text;
  box.hidden = false;
  clearTimeout(timer);
  timer = setTimeout(() => { box.hidden = true; }, 5000);
}

/** Mostra uma pergunta e devolve true se a pessoa confirmar. */
export function confirm(title, text, action, danger = false) {
  const dialog = document.getElementById("dialog");
  return new Promise((resolve) => {
    dialog.replaceChildren(el("form", { method: "dialog" }, el("h2", {}, title), el("p", {}, text),
      el("div", { className: "row end" }, el("button", { value: "" }, "Cancelar"), el("button", { value: "yes", className: danger ? "danger" : "primary" }, action))));
    dialog.returnValue = "";
    dialog.onclose = () => resolve(dialog.returnValue === "yes");
    dialog.showModal();
  });
}
