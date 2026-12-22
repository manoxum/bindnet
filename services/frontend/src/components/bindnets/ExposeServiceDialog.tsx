import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { SelectNative } from "@/components/ui/select-native";
import { suggestedName } from "@/lib/exposures";

interface ExposeServiceDialogProps {
  service: string | null;
  /** Serviço do tipo zona (*.serviço): a exposição atende também *.nome. */
  wildcard: boolean;
  zones: string[];
  localTlds: string[];
  pending: boolean;
  onClose: () => void;
  onSubmit: (body: { service: string; name: string; zone: string }) => void;
}

// Escolhe o nome com que o serviço local fica acessível nos Bindnets
// remotos: <nome>.<zona da malha deste nó>.
export function ExposeServiceDialog({ service, wildcard, zones, localTlds, pending, onClose, onSubmit }: ExposeServiceDialogProps) {
  const [name, setName] = useState("");
  const [zone, setZone] = useState("");

  useEffect(() => {
    if (!service) return;
    setName(suggestedName(service, localTlds));
    setZone(zones[0] ?? "");
    // Só ao abrir para outro serviço: as listas mudam de referência a cada render.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [service]);

  const cleanName = name.trim().toLowerCase().replace(/^\.+|\.+$/g, "");
  const preview = cleanName && zone ? `${cleanName}.${zone}` : "";

  return (
    <Dialog open={!!service} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Expor na malha</DialogTitle>
          <DialogDescription className="break-all">{service}</DialogDescription>
        </DialogHeader>
        {zones.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            Este nó ainda não tem zona da malha. Defina <strong>DOMAINS</strong> em DNS (ex.: xcosta.bnet.com) para poder expor serviços.
          </p>
        ) : (
          <div className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="expose-name">Nome na malha</Label>
              <Input
                id="expose-name"
                autoFocus
                value={name}
                placeholder="tomatos"
                onChange={(event) => setName(event.target.value)}
                onKeyDown={(event) => {
                  if (event.key === "Enter" && service && preview) onSubmit({ service, name: cleanName, zone });
                }}
              />
            </div>
            {zones.length > 1 && (
              <div className="space-y-2">
                <Label htmlFor="expose-zone">Zona da malha</Label>
                <SelectNative id="expose-zone" value={zone} onChange={(event) => setZone(event.target.value)}>
                  {zones.map((item) => (
                    <option key={item} value={item}>
                      {item}
                    </option>
                  ))}
                </SelectNative>
              </div>
            )}
            <div className="rounded-md border bg-muted/30 px-3 py-2 text-sm">
              <p className="text-xs text-muted-foreground">Os Bindnets remotos acedem por</p>
              <p className="break-all font-mono">{preview || "—"}</p>
              {wildcard && preview && (
                <p className="mt-1 break-all text-xs text-muted-foreground">
                  e cada subdomínio: <span className="font-mono">*.{preview}</span> → <span className="font-mono">*.{service}</span>
                </p>
              )}
            </div>
          </div>
        )}
        <DialogFooter className="gap-2">
          <Button variant="outline" onClick={onClose}>
            Cancelar
          </Button>
          <Button
            disabled={!service || !preview || pending}
            onClick={() => service && onSubmit({ service, name: cleanName, zone })}
          >
            {pending ? "A expor..." : "Expor"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
