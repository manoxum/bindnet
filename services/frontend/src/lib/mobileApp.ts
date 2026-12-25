import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";

/** Um endereço por onde o celular pode descarregar o app. */
export interface MobileAppChannel {
  kind: "gateway" | "lan" | "portal";
  label: string;
  url: string;
}

export interface MobileApp {
  available: boolean;
  version: string;
  size: number;
  channels: MobileAppChannel[];
}

export function useMobileApp(enabled: boolean) {
  return useQuery({
    queryKey: ["mesh", "mobile-app"],
    queryFn: () => api.get<MobileApp>("/mesh/mobile-app"),
    enabled,
    staleTime: 0,
  });
}
