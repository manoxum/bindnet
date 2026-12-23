import { useState } from "react";
import { FolderPlus } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { SelectNative } from "@/components/ui/select-native";
import { useHostFolders } from "@/components/files/useHostFolders";

interface Props {
  /** "" = só no painel; "." = a raiz; senão a subpasta relativa. */
  value: string;
  onChange: (folder: string) => void;
}

// Escolha da pasta do host onde a caixa de receção guarda os ficheiros recebidos.
export function HostFolderPicker({ value, onChange }: Props) {
  const { folders, createFolder } = useHostFolders();
  const [creating, setCreating] = useState(false);
  const [newFolder, setNewFolder] = useState("");
  const data = folders.data;

  if (data && !data.available) {
    return (
      <p className="text-xs text-muted-foreground">
        Para guardar os ficheiros recebidos numa pasta deste computador, defina <code>BINDNET_HOST_FILES_DIR</code> e
        reinicie o backend.
      </p>
    );
  }

  const create = () =>
    createFolder.mutate(newFolder, {
      onSuccess: ({ path }) => {
        onChange(path);
        setNewFolder("");
        setCreating(false);
      },
    });

  return (
    <div className="space-y-2">
      <Label htmlFor="box-folder">Guardar também na pasta</Label>
      <div className="flex flex-col gap-2 sm:flex-row">
        <SelectNative id="box-folder" value={value} disabled={!data} onChange={(e) => onChange(e.target.value)}>
          <option value="">Só no painel (não copiar para o computador)</option>
          <option value=".">{data?.root || "Pasta do host"} (raiz)</option>
          {(data?.folders ?? []).map((folder) => (
            <option key={folder} value={folder}>
              {folder}
            </option>
          ))}
        </SelectNative>
        <Button type="button" variant="outline" aria-label="Nova pasta" disabled={!data} onClick={() => setCreating((open) => !open)}>
          <FolderPlus className="h-4 w-4" />
          <span className="sm:hidden lg:inline">Nova pasta</span>
        </Button>
      </div>
      {creating && (
        <div className="flex flex-col gap-2 sm:flex-row">
          <Input
            aria-label="Nome da nova pasta"
            value={newFolder}
            maxLength={240}
            placeholder="ex.: Fotos/Dezembro"
            onChange={(e) => setNewFolder(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && newFolder.trim() && create()}
          />
          <Button type="button" disabled={!newFolder.trim() || createFolder.isPending} onClick={create}>
            Criar pasta
          </Button>
        </div>
      )}
      {data?.root && (
        <p className="text-xs text-muted-foreground">
          Os ficheiros continuam na lista acima e são copiados para <code>{data.root}</code>
          {value && value !== "." ? <code>/{value}</code> : null}; nada é substituído.
        </p>
      )}
    </div>
  );
}
