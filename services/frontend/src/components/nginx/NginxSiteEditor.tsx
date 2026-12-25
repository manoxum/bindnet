import { useEffect, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from "@/components/ui/dialog";
import { api, ApiError } from "@/lib/api";

interface NginxSiteEditorProps {
  /** Nome do site a editar; null cria um site novo. */
  name: string | null;
  onClose: () => void;
  onSaved: () => void;
}

const newSiteTemplate = `server {
    listen 80;
    listen [::]:80;
    server_name exemplo.local.com;

    location / {
        proxy_pass http://servico:80;
    }
}
`;

export function NginxSiteEditor({ name, onClose, onSaved }: NginxSiteEditorProps) {
  const creating = name === null;
  const [siteName, setSiteName] = useState(name ?? "");
  const [content, setContent] = useState(creating ? newSiteTemplate : "");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  const site = useQuery({
    queryKey: ["nginx", "site", name],
    queryFn: () => api.get<{ name: string; content: string }>(`/nginx/sites/${encodeURIComponent(name!)}`),
    enabled: !creating,
  });
  useEffect(() => {
    if (site.data) setContent(site.data.content);
  }, [site.data]);

  async function save() {
    setSaving(true);
    setError("");
    try {
      await api.put(`/nginx/sites/${encodeURIComponent(siteName.trim())}`, { content, enable: creating });
      onSaved();
      onClose();
    } catch (e) {
      setError(e instanceof ApiError ? e.message : "Não foi possível guardar o site.");
    } finally {
      setSaving(false);
    }
  }

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-3xl">
        <DialogHeader>
          <DialogTitle>{creating ? "Novo site" : `Editar ${name}`}</DialogTitle>
          <DialogDescription>
            O nginx valida a configuração (nginx -t) antes de recarregar; se recusar, o site volta ao estado anterior.
          </DialogDescription>
        </DialogHeader>
        <div className="space-y-3">
          {creating && (
            <div className="space-y-2">
              <Label htmlFor="nginx-site-name">Nome do arquivo</Label>
              <Input
                id="nginx-site-name"
                placeholder="ex.: exemplo.local.com"
                value={siteName}
                onChange={(e) => setSiteName(e.target.value)}
              />
            </div>
          )}
          <Textarea
            aria-label="Configuração do site"
            className="min-h-[360px] font-mono text-xs"
            spellCheck={false}
            value={content}
            onChange={(e) => setContent(e.target.value)}
            disabled={site.isLoading}
          />
          {error && (
            <pre role="alert" className="max-h-40 overflow-auto whitespace-pre-wrap rounded bg-destructive/10 p-2 text-xs text-destructive">
              {error}
            </pre>
          )}
        </div>
        <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
          <Button variant="outline" onClick={onClose} disabled={saving}>
            Cancelar
          </Button>
          <Button onClick={() => void save()} disabled={saving || !siteName.trim() || !content.trim()}>
            {saving ? "A validar..." : "Guardar e recarregar"}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
