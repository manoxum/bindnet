import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import { useVpnAction } from "@/components/vpn/useVpn";

export const SNX_KEY = ["vpn", "snx"];

export interface SnxStatus {
  state: "unset" | "off" | "connecting" | "waiting" | "trust" | "failed" | "connected";
  server?: string;
  username?: string;
  error?: string;
  fingerprint?: string;
  session: { officeIp?: string; dns?: string[]; suffix?: string; timeout?: string };
  networks: string[];
  skipped?: string[];
}

export interface SnxAccess {
  host: boolean;
  macs: string[];
}

export interface SnxOverview {
  status: SnxStatus | null;
  access: SnxAccess;
  conflicts: { network: string; local: string; device: string }[];
  problem: string;
}

export function useSnx() {
  return useQuery<SnxOverview>({
    queryKey: SNX_KEY,
    queryFn: () => api.get<SnxOverview>("/vpn/snx"),
    refetchInterval: (query) => (["connecting", "waiting"].includes(query.state.data?.status?.state ?? "") ? 2_000 : 10_000),
  });
}

export function useSnxAction<T = void>(run: (input: T) => Promise<unknown>, successMessage: string) {
  return useVpnAction(run, successMessage, [SNX_KEY]);
}
