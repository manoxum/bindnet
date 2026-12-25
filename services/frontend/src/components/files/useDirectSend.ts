import { useCallback, useRef, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import type { FilePeer } from "@/components/files/usePeerFiles";
import type { ShareDraft } from "@/lib/pick-files";
import { MAX_SHARE_FILE_BYTES, uploadFile } from "@/lib/upload-file";

export interface DirectJob {
  id: number;
  name: string;
  size: number;
  peer: FilePeer;
  /** 0 a 1; com 1 o servidor ainda está a entregar ao destino. */
  progress: number;
  state: "queued" | "sending" | "done" | "failed";
  error?: string;
  open: () => Promise<File>;
}

// Envio direto a um computador ou celular da malha, um ficheiro de cada vez (é o
// que cada par aceita). Uma pasta segue como os ficheiros que tem dentro.
export function useDirectSend() {
  const queryClient = useQueryClient();
  const [jobs, setJobs] = useState<DirectJob[]>([]);
  const nextId = useRef(1);
  const queue = useRef<Promise<void>>(Promise.resolve());

  const update = useCallback((id: number, change: Partial<DirectJob>) => setJobs((list) => list.map((job) => (job.id === id ? { ...job, ...change } : job))), []);

  const run = useCallback(
    (job: DirectJob) => {
      queue.current = queue.current.then(async () => {
        try {
          if (job.size > MAX_SHARE_FILE_BYTES) throw new Error("Maior do que 128 MB: partilhe-o por link.");
          update(job.id, { state: "sending", progress: 0, error: undefined });
          await uploadFile(`/api/files/peers/${job.peer.id}/upload`, await job.open(), (progress) => update(job.id, { progress }));
          update(job.id, { state: "done", progress: 1 });
          void queryClient.invalidateQueries({ queryKey: ["files"] });
        } catch (error) {
          update(job.id, { state: "failed", error: error instanceof Error ? error.message : "Falha no envio" });
        }
      });
    },
    [queryClient, update],
  );

  const send = useCallback(
    (peer: FilePeer, drafts: ShareDraft[]) => {
      const added = drafts
        .flatMap((draft) => draft.entries)
        .map((entry): DirectJob => ({ id: nextId.current++, name: entry.path.split("/").pop() || entry.path, size: entry.size, peer, progress: 0, state: "queued", open: entry.open }));
      setJobs((list) => [...added, ...list]);
      added.forEach(run);
    },
    [run],
  );

  const retry = useCallback(
    (job: DirectJob) => {
      update(job.id, { state: "queued", error: undefined });
      run(job);
    },
    [run, update],
  );
  const clear = useCallback(() => setJobs((list) => list.filter((job) => job.state === "queued" || job.state === "sending")), []);
  return { jobs, send, retry, clear };
}
