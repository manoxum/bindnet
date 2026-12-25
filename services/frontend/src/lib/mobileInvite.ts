import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";

// Convite do app Android: o que o QR leva para o celular saber onde pedir o emparelhamento.
export interface MobileInvite {
  v: number;
  name: string;
  fingerprint: string;
  gateway?: string;
  channels: string[];
  discoverPort: string;
}

const DEFAULT_PORT = ":8531";

// bindnet://pair?f=<fingerprint>&n=<nome>&g=<gateway>&c=<canais>: o app lê-o do
// QR ou de um link. Curto de propósito (sem JSON, «https://» nem a porta padrão):
// quanto menos texto, maiores os quadrados do QR e mais fácil a leitura.
export function inviteUri(invite: MobileInvite) {
  const channels = invite.channels.map((channel) => (channel.endsWith(DEFAULT_PORT) ? channel.slice(0, -DEFAULT_PORT.length) : channel));
  const fields = [`f=${invite.fingerprint}`, `n=${encodeURIComponent(invite.name)}`];
  if (invite.gateway) fields.push(`g=${invite.gateway.replace(/^https:\/\//, "")}`);
  if (channels.length) fields.push(`c=${channels.join(",")}`);
  return `bindnet://pair?${fields.join("&")}`;
}

export function useMobileInvite(enabled: boolean) {
  return useQuery({
    queryKey: ["mesh", "mobile-invite"],
    queryFn: () => api.get<MobileInvite>("/mesh/mobile-invite"),
    enabled,
    staleTime: 0,
  });
}

/** Um nome que este computador resolve e pode libertar a um celular. */
export interface MobileService {
  name: string;
  kind: "local" | "exposed" | "mesh";
  subdomains: boolean;
  tls: boolean;
}

export function useMobileServices(enabled = true) {
  return useQuery({
    queryKey: ["mesh", "mobile-services"],
    queryFn: () => api.get<MobileService[]>("/mesh/mobile-services"),
    enabled,
  });
}
