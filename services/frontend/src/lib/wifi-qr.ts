// Formato padrao de QR Wi-Fi (lido por Android/iOS): "nopass" pula o
// campo de senha inteiro - diferente de WPA com senha vazia, que a
// maioria dos leitores rejeita ou trata como rede protegida quebrada.
export function wifiQrValue(ssid: string, password: string, open: boolean) {
  const escape = (value: string) => value.replace(/([\\;,:"])/g, "\\$1");
  if (open) {
    return `WIFI:T:nopass;S:${escape(ssid)};;`;
  }
  return `WIFI:T:WPA;S:${escape(ssid)};P:${escape(password)};;`;
}

export interface WifiCredentials {
  ssid: string;
  password: string;
  open: boolean;
}

/** Lê SSID/senha/rede aberta da config do hotspot (chaves WIFI_*). */
export function wifiFromConfig(config: Record<string, string> | undefined): WifiCredentials | undefined {
  const ssid = config?.WIFI_SSID ?? "";
  const open = config?.WIFI_OPEN === "true";
  const password = config?.WIFI_PASSWORD ?? "";
  if (!ssid || (!open && !password)) return undefined;
  return { ssid, password, open };
}
