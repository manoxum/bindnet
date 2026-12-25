import { Download, Pencil, ShieldCheck, ShieldX, Trash2 } from "lucide-react";
import { Button, buttonVariants } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { allCertificateDomains, type Certificate } from "@/components/certificates/certificate-types";
import type { CertificateListProps } from "@/components/certificates/CertificateTable";

interface CertificateCardProps {
  certificate: Certificate;
  revoked?: boolean;
  revokePending?: boolean;
  permanentDeletePending?: boolean;
  onRevoke?: (id: string) => void;
  onPermanentDelete?: (id: string) => void;
  onEdit?: (certificate: Certificate) => void;
}

function CertificateCard({
  certificate,
  revoked = false,
  revokePending = false,
  permanentDeletePending = false,
  onRevoke,
  onPermanentDelete,
  onEdit,
}: CertificateCardProps) {
  const domains = allCertificateDomains(certificate);
  return (
    <div className="flex min-w-0 flex-col rounded-lg border bg-card p-4 text-card-foreground">
      <div className="flex items-start justify-between gap-3">
        <div className="flex min-w-0 items-center gap-3">
          <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-muted">
            {revoked ? (
              <ShieldX className="h-4 w-4 text-muted-foreground" />
            ) : (
              <ShieldCheck className="h-4 w-4 text-primary" />
            )}
          </div>
          <p className="truncate font-medium" title={certificate.name}>{certificate.name}</p>
        </div>
        <Badge variant={revoked ? "secondary" : "success"}>{revoked ? "revogado" : "válido"}</Badge>
      </div>
      {domains.length > 0 && (
        <p className="mt-2 truncate text-xs text-muted-foreground" title={domains.join(", ")}>
          {domains.join(", ")}
        </p>
      )}
      <p className="mt-3 text-xs text-muted-foreground">
        {revoked ? "Revogado em" : "Expira em"}{" "}
        {new Date(revoked ? certificate.revokedAt! : certificate.expiresAt).toLocaleDateString()}
      </p>
      <div className="mt-auto flex items-center justify-end gap-1.5 pt-4">
        <a
          href={`/api/certificates/${certificate.id}/download`}
          download
          aria-label={`Descarregar ${certificate.name}`}
          title="Descarregar"
          className={buttonVariants({ variant: "ghost", size: "sm" })}
        >
          <Download className="h-4 w-4" />
        </a>
        {revoked ? (
          <Button
            variant="outline"
            size="sm"
            className="text-destructive hover:text-destructive"
            disabled={permanentDeletePending}
            onClick={() => onPermanentDelete?.(certificate.id)}
          >
            <Trash2 className="h-4 w-4" />
            Eliminar
          </Button>
        ) : (
          <>
            <Button variant="outline" size="sm" onClick={() => onEdit?.(certificate)}>
              <Pencil className="h-4 w-4" />
              Editar
            </Button>
            <Button
              variant="ghost"
              size="sm"
              title="Revogar"
              className="text-destructive hover:text-destructive"
              aria-label={`Revogar ${certificate.name}`}
              disabled={revokePending}
              onClick={() => onRevoke?.(certificate.id)}
            >
              <Trash2 className="h-4 w-4" />
            </Button>
          </>
        )}
      </div>
    </div>
  );
}

export function CertificateGrid({ certificates, emptyMessage, ...rest }: CertificateListProps) {
  if (certificates.length === 0) {
    return (
      <div className="rounded-lg border border-dashed px-4 py-8 text-center text-sm text-muted-foreground">
        {emptyMessage}
      </div>
    );
  }

  return (
    <div className="grid grid-cols-1 gap-3 lg:grid-cols-2 xl:grid-cols-3">
      {certificates.map((certificate) => (
        <CertificateCard key={certificate.id} certificate={certificate} {...rest} />
      ))}
    </div>
  );
}
