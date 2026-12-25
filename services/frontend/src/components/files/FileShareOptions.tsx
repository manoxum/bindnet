import { Globe, Network, Send } from "lucide-react";
import { Switch } from "@/components/ui/switch";
import { SelectNative } from "@/components/ui/select-native";
import { peerLabel, usePeerFiles } from "@/components/files/usePeerFiles";
import { useSharedFiles, type SharedFile } from "@/components/files/useSharedFiles";

// Opções de partilha de um ficheiro: link público (gateway/Pangolin da
// malha), visibilidade para os pares e envio a um par.
export function FileShareOptions({ file, onPublicLink }: { file: SharedFile; onPublicLink: (url: string) => void }) {
  const { setPublic, setPeerVisible } = useSharedFiles();
  const { peers, send } = usePeerFiles("");
  return (
    <div className="flex flex-wrap items-center gap-x-4 gap-y-2 mt-2 border-t pt-3 text-xs text-muted-foreground">
      <label className="flex items-center gap-2">
        <Switch aria-label="Link público" checked={!!file.publicLink} onCheckedChange={(enabled) => setPublic.mutate({ id: file.id, enabled })} />
        <Globe className="h-3.5 w-3.5" /> Link público
      </label>
      {file.publicUrl && (
        <button type="button" className="-my-2 py-2 underline" onClick={() => onPublicLink(file.publicUrl!)}>
          ver link/QR
        </button>
      )}
      <label className="flex items-center gap-2">
        <Switch aria-label="Visível para pares" checked={!!file.peerVisible} onCheckedChange={(visible) => setPeerVisible.mutate({ id: file.id, visible })} />
        <Network className="h-3.5 w-3.5" /> Visível para pares
      </label>
      {(peers.data?.length ?? 0) > 0 && (
        <label className="flex items-center gap-2">
          <Send className="h-3.5 w-3.5" />
          <SelectNative
            className="h-9 w-44 text-xs"
            value=""
            disabled={send.isPending}
            aria-label="Enviar a um par"
            onChange={(e) => e.target.value && send.mutate({ id: file.id, peer: e.target.value })}
          >
            <option value="">{send.isPending ? "A enviar…" : "Enviar a um par…"}</option>
            {(peers.data ?? []).map((p) => (
              <option key={p.id} value={p.id}>
                {peerLabel(p)}
              </option>
            ))}
          </SelectNative>
        </label>
      )}
    </div>
  );
}
