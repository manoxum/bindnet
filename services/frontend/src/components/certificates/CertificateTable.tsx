import { Download, Pencil, Trash2 } from "lucide-react";
import { Button, buttonVariants } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { allCertificateDomains, type Certificate } from "@/components/certificates/certificate-types";

export interface CertificateListProps {
  certificates: Certificate[];
  emptyMessage: string;
  revoked?: boolean;
  revokePending?: boolean;
  permanentDeletePending?: boolean;
  onRevoke?: (id: string) => void;
  onPermanentDelete?: (id: string) => void;
  onEdit?: (certificate: Certificate) => void;
}

export function CertificateTable({
  certificates,
  emptyMessage,
  revoked = false,
  revokePending = false,
  permanentDeletePending = false,
  onRevoke,
  onPermanentDelete,
  onEdit,
}: CertificateListProps) {
  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>Nome</TableHead>
          <TableHead>{revoked ? "Revogado em" : "Expira em"}</TableHead>
          <TableHead className="hidden sm:table-cell">Status</TableHead>
          <TableHead className="text-right">Ações</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {certificates.map((cert) => {
          const domains = allCertificateDomains(cert);
          return (
            <TableRow key={cert.id}>
              <TableCell className="max-w-[10rem] sm:max-w-[18rem] xl:max-w-md">
                <div className="truncate font-medium" title={cert.name}>{cert.name}</div>
                {domains.length > 0 && (
                  <div className="truncate text-xs text-muted-foreground" title={domains.join(", ")}>
                    {domains.join(", ")}
                  </div>
                )}
              </TableCell>
              <TableCell className="whitespace-nowrap">{new Date(revoked ? cert.revokedAt! : cert.expiresAt).toLocaleDateString()}</TableCell>
              <TableCell className="hidden sm:table-cell">
                <Badge variant={revoked ? "secondary" : "success"}>{revoked ? "revogado" : "válido"}</Badge>
              </TableCell>
              <TableCell>
                <div className="flex justify-end gap-1.5">
                <a
                  href={`/api/certificates/${cert.id}/download`}
                  download
                  aria-label={`Descarregar ${cert.name}`}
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
                    onClick={() => onPermanentDelete?.(cert.id)}
                  >
                    <Trash2 className="h-4 w-4" />
                    Eliminar
                  </Button>
                ) : (
                  <>
                    <Button variant="outline" size="sm" aria-label={`Editar ${cert.name}`} onClick={() => onEdit?.(cert)}>
                      <Pencil className="h-4 w-4" />
                      <span className="hidden sm:inline">Editar</span>
                    </Button>
                    <Button
                      variant="ghost"
                      size="sm"
                      title="Revogar"
                      className="text-destructive hover:text-destructive"
                      aria-label={`Revogar ${cert.name}`}
                      disabled={revokePending}
                      onClick={() => onRevoke?.(cert.id)}
                    >
                      <Trash2 className="h-4 w-4" />
                    </Button>
                  </>
                )}
                </div>
              </TableCell>
            </TableRow>
          );
        })}
        {certificates.length === 0 && (
          <TableRow>
            <TableCell colSpan={4} className="py-8 text-center text-muted-foreground">
              {emptyMessage}
            </TableCell>
          </TableRow>
        )}
      </TableBody>
    </Table>
  );
}
