// PWA só na superfície administrativa: o portal cativo (outro hostname)
// não deve oferecer "instalar app" a quem só entrou no Wi-Fi. O manifest é
// ligado aqui, e não no index.html partilhado pelas duas superfícies.
export function enableAdminPwa() {
  if (!document.querySelector('link[rel="manifest"]')) {
    const link = document.createElement("link");
    link.rel = "manifest";
    link.href = "/manifest.webmanifest";
    document.head.appendChild(link);
  }
  // Service workers exigem contexto seguro (HTTPS com a CA confiada, ou
  // localhost); fora disso o painel funciona igual, só não é instalável.
  // Na porta do dev server do Vite (9090) não regista, para não guardar
  // módulos de desenvolvimento.
  if (!("serviceWorker" in navigator) || !window.isSecureContext || location.port === "9090") return;
  window.addEventListener("load", () => {
    navigator.serviceWorker.register("/sw.js").catch((error) => {
      console.warn("[frontend] falha ao registar o service worker", error);
    });
  });
}
