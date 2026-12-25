import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { api, ApiError } from "@/lib/api";

interface NotifyConfig {
  ntfyUrl: string;
  telegramConfigured: boolean;
  telegramChatId: string;
  telegramToken?: string;
  clearTelegram?: boolean;
  alertNewDevice: boolean;
  alertDailyUsageMb: number;
}

const failed = (error: unknown) => toast.error(error instanceof ApiError ? error.message : "Falha nas notificações");

export function NotificationsCard() {
  const queryClient = useQueryClient();
  const config = useQuery<NotifyConfig>({ queryKey: ["notify", "config"], queryFn: () => api.get("/notify/config") });
  const [form, setForm] = useState<NotifyConfig | undefined>();
  useEffect(() => {
    if (config.data) setForm({ ...config.data, telegramToken: "" });
  }, [config.data]);
  const save = useMutation({
    mutationFn: (next: NotifyConfig) => api.put<NotifyConfig>("/notify/config", next),
    onSuccess: (saved) => {
      queryClient.setQueryData(["notify", "config"], saved);
      toast.success("Notificações guardadas.");
    },
    onError: failed,
  });
  const test = useMutation({ mutationFn: () => api.post("/notify/test"), onSuccess: () => toast.success("Teste enviado."), onError: failed });
  if (!form) {
    if (config.isError) return <p role="alert" className="text-sm text-destructive">Não foi possível carregar esta configuração.</p>;
    return <div className="h-64 animate-pulse rounded-lg border bg-muted/30" />;
  }
  const set = (patch: Partial<NotifyConfig>) => setForm({ ...form, ...patch });

  return (
    <Card>
      <CardHeader>
        <CardTitle>Notificações</CardTitle>
        <CardDescription>
          Para onde vão os avisos do monitor, de dispositivos novos e de consumo alto. ntfy funciona com a app ntfy no
          telemóvel; Telegram precisa de um bot (token do @BotFather) e do chat ID.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4 [&>*]:max-w-3xl">
        <div className="space-y-2">
          <Label htmlFor="notify-ntfy">Tópico ntfy (URL)</Label>
          <Input id="notify-ntfy" value={form.ntfyUrl} onChange={(e) => set({ ntfyUrl: e.target.value })} placeholder="https://ntfy.sh/bindnet-xxxx" />
        </div>
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="space-y-2">
            <Label htmlFor="notify-telegram-token">Token do bot Telegram</Label>
            <Input id="notify-telegram-token" type="password" autoComplete="off" value={form.telegramToken ?? ""} onChange={(e) => set({ telegramToken: e.target.value })} placeholder={form.telegramConfigured ? "•••••• (guardado)" : "123456:ABC…"} />
          </div>
          <div className="space-y-2">
            <Label htmlFor="notify-telegram-chat">Chat ID</Label>
            <Input id="notify-telegram-chat" value={form.telegramChatId} onChange={(e) => set({ telegramChatId: e.target.value })} placeholder="ex.: 123456789" />
          </div>
        </div>
        <div className="flex items-center gap-3">
          <Switch id="notify-new-device" checked={form.alertNewDevice} onCheckedChange={(alertNewDevice) => set({ alertNewDevice })} />
          <Label htmlFor="notify-new-device">Avisar quando aparece um dispositivo novo na rede</Label>
        </div>
        <div className="space-y-2">
          <Label htmlFor="notify-usage">Avisar quando um dispositivo do hotspot passa (MB por dia, 0 = não avisar)</Label>
          <Input id="notify-usage" type="number" min={0} className="sm:w-40" value={form.alertDailyUsageMb} onChange={(e) => set({ alertDailyUsageMb: Math.max(0, Number(e.target.value) || 0) })} />
        </div>
      </CardContent>
      <CardFooter className="flex flex-col items-stretch gap-2 border-t py-4 sm:flex-row sm:justify-end">
        {form.telegramConfigured && (
          <Button variant="ghost" onClick={() => save.mutate({ ...form, clearTelegram: true })}>
            Remover Telegram
          </Button>
        )}
        <Button variant="outline" disabled={test.isPending} onClick={() => test.mutate()}>
          Enviar teste
        </Button>
        <Button disabled={save.isPending} onClick={() => save.mutate(form)}>
          Guardar
        </Button>
      </CardFooter>
    </Card>
  );
}
