import { useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { ArrowLeft, Download, QrCode, Trash2 } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { EmptyState } from "@/components/bindnets/EmptyState";
import { formatQuotaValue } from "@/components/hotspot/hotspot-limits-types";
import { downloadVoucherBatchPdf } from "@/components/hotspot/hotspot-voucher-pdf";
import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import { wifiFromConfig } from "@/lib/wifi-qr";
import { HotspotVoucherQrDialog } from "@/components/hotspot/HotspotVoucherQrDialog";
import { useHotspotVoucherBatch, useHotspotVouchers } from "@/components/hotspot/useHotspotVoucherQueries";
import { useHotspotVoucherMutations } from "@/components/hotspot/useHotspotVoucherMutations";
import type { HotspotVoucher, HotspotVoucherStatus } from "@/components/hotspot/hotspot-voucher-types";
import { usePageHeader } from "@/hooks/usePageHeader";

const STATUS_LABELS: Record<HotspotVoucherStatus, string> = {
  active: "Ativo",
  redeemed: "Resgatado",
  revoked: "Anulado",
};

const STATUS_BADGE_VARIANT: Record<HotspotVoucherStatus, "default" | "secondary" | "outline"> = {
  active: "default",
  redeemed: "secondary",
  revoked: "outline",
};

// Detalhe de um lote de vouchers: lista os codigos individuais e
// permite baixar o lote inteiro em PDF ou anular um voucher ainda nao
// resgatado (ver services/backend/hotspot_voucher_batches.go).
export function HotspotVoucherBatchDetailPage() {
  const { id: batchId } = useParams();
  const navigate = useNavigate();
  const batch = useHotspotVoucherBatch(batchId ?? "");
  const vouchers = useHotspotVouchers(undefined, batchId);
  const { revoke } = useHotspotVoucherMutations();
  const hotspotConfig = useQuery<Record<string, string>>({
    queryKey: ["hotspot", "config"],
    queryFn: () => api.get<Record<string, string>>("/hotspot/config"),
  });
  const wifi = wifiFromConfig(hotspotConfig.data);
  const [revoking, setRevoking] = useState<HotspotVoucher | null>(null);
  const [qrCode, setQrCode] = useState<string | null>(null);

  usePageHeader({ title: batchId ? `Lote ${batchId}` : "Lote de vouchers" });

  if (batch.isError) {
    return (
      <div className="space-y-4">
        <Button variant="ghost" size="sm" className="-ml-3 text-muted-foreground" onClick={() => navigate("/hotspot")}>
          <ArrowLeft className="h-4 w-4" />
          Hotspot
        </Button>
        <EmptyState label="Lote não encontrado." />
      </div>
    );
  }

  if (!batch.data) {
    return <div className="h-80 animate-pulse rounded-lg border bg-muted/30" />;
  }

  const amountLabel = formatQuotaValue(batch.data.amountBytes, batch.data.amountUnit);

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <CardTitle>
            {batch.data.quantity} voucher(s) de {amountLabel}
            {batch.data.note ? ` · ${batch.data.note}` : ""}
          </CardTitle>
          <div className="flex flex-wrap gap-2 xl:shrink-0">
            <Button
              size="sm"
              variant="outline"
              disabled={!vouchers.data?.length}
              onClick={() => vouchers.data && downloadVoucherBatchPdf(batch.data, vouchers.data)}
            >
              <Download className="h-4 w-4" />
              Baixar PDF
            </Button>
            <Button
              size="sm"
              variant="outline"
              disabled={!vouchers.data?.length || !wifi}
              title={wifi ? undefined : "Configure o SSID/senha do hotspot primeiro"}
              onClick={() => vouchers.data && downloadVoucherBatchPdf(batch.data, vouchers.data, wifi)}
            >
              <Download className="h-4 w-4" />
              Cartões de convidado
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Código</TableHead>
                <TableHead>Status</TableHead>
                <TableHead className="hidden sm:table-cell">Resgatado por</TableHead>
                <TableHead className="text-right">Ações</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {(vouchers.data ?? []).map((voucher) => (
                <TableRow key={voucher.code}>
                  <TableCell className="whitespace-nowrap font-mono text-xs">{voucher.code}</TableCell>
                  <TableCell>
                    <Badge variant={STATUS_BADGE_VARIANT[voucher.status]}>{STATUS_LABELS[voucher.status]}</Badge>
                  </TableCell>
                  <TableCell className="hidden font-mono text-xs sm:table-cell">
                    {voucher.redeemedByMac ? `${voucher.redeemedByMac} · ${new Date(voucher.redeemedAt!).toLocaleString()}` : "-"}
                  </TableCell>
                  <TableCell className="pl-0 sm:pl-3">
                    <div className="flex justify-end gap-0 sm:gap-2">
                      <Button variant="ghost" size="sm" aria-label="Ver QR code" title="Ver QR code" onClick={() => setQrCode(voucher.code)}>
                        <QrCode className="h-4 w-4" />
                      </Button>
                      {voucher.status === "active" && (
                        <Button variant="ghost" size="sm" aria-label="Anular voucher" title="Anular voucher" onClick={() => setRevoking(voucher)}>
                          <Trash2 className="h-4 w-4" />
                        </Button>
                      )}
                    </div>
                  </TableCell>
                </TableRow>
              ))}
              {vouchers.data?.length === 0 && (
                <TableRow>
                  <TableCell colSpan={4} className="py-8 text-center text-muted-foreground">
                    Nenhum voucher neste lote.
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      <ConfirmDialog
        open={revoking !== null}
        onOpenChange={(open) => !open && setRevoking(null)}
        title="Anular voucher"
        description={`O voucher "${revoking?.code}" não poderá mais ser resgatado. Continuar?`}
        confirmLabel="Anular"
        variant="destructive"
        pending={revoke.isPending}
        onConfirm={() => revoking && revoke.mutate(revoking.code, { onSuccess: () => setRevoking(null) })}
      />

      <HotspotVoucherQrDialog code={qrCode} onOpenChange={(open) => !open && setQrCode(null)} />
    </div>
  );
}
