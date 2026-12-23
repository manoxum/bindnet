import { api, ApiError } from "@/lib/api";
import type { JantitResult } from "@/components/vpn/jantit-types";

export interface JantitCompletion {
  token?: string;
  manual?: boolean;
  username?: string;
  password?: string;
}

export class JantitError extends Error {
  code = "unknown";
  retryable = false;
  accountCreated = false;
}

export async function completeJantit(id: string, input: JantitCompletion): Promise<JantitResult> {
  try {
    return await api.post<JantitResult>(`/vpn/jantit/sessions/${encodeURIComponent(id)}/complete`, input);
  } catch (error) {
    const failure = new JantitError(error instanceof Error ? error.message : "Não foi possível concluir a conta VPN Jantit.");
    if (error instanceof ApiError) {
      try {
        const details: unknown = JSON.parse(error.message);
        if (details && typeof details === "object" && "message" in details && typeof details.message === "string") {
          failure.message = details.message;
          if ("code" in details && typeof details.code === "string") failure.code = details.code;
          failure.retryable = "retryable" in details && details.retryable === true;
          failure.accountCreated = "accountCreated" in details && details.accountCreated === true;
        }
      } catch {
        // Respostas de versões anteriores e erros HTTP comuns continuam legíveis.
      }
    }
    throw failure;
  }
}
