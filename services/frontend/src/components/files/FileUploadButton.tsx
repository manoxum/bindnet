import { useRef, useState } from "react";
import { Upload } from "lucide-react";
import { toast } from "sonner";
import { Button, type ButtonProps } from "@/components/ui/button";
import { MAX_SHARE_FILE_BYTES, uploadFile } from "@/lib/upload-file";

interface FileUploadButtonProps {
  url: string;
  label?: string;
  variant?: ButtonProps["variant"];
  size?: ButtonProps["size"];
  onUploaded: () => void;
}

// Escolhe um ou mais ficheiros e envia-os um a um, com progresso.
export function FileUploadButton({ url, label = "Enviar ficheiros", variant, size, onUploaded }: FileUploadButtonProps) {
  const input = useRef<HTMLInputElement>(null);
  const [progress, setProgress] = useState<string | null>(null);

  const send = async (list: FileList | null) => {
    const files = Array.from(list ?? []);
    for (const [index, file] of files.entries()) {
      if (file.size > MAX_SHARE_FILE_BYTES) {
        toast.error(`${file.name}: maior que 128 MB.`);
        continue;
      }
      try {
        await uploadFile(url, file, (fraction) => setProgress(`${index + 1}/${files.length} · ${Math.round(fraction * 100)}%`));
        onUploaded();
      } catch (error) {
        toast.error(`${file.name}: ${error instanceof Error ? error.message : "falha no envio"}`);
      }
    }
    setProgress(null);
    if (input.current) input.current.value = "";
  };

  return (
    <>
      <input ref={input} type="file" multiple className="hidden" onChange={(event) => send(event.target.files)} />
      <Button variant={variant} size={size} disabled={progress !== null} onClick={() => input.current?.click()}>
        <Upload className="h-4 w-4" />
        {progress ?? label}
      </Button>
    </>
  );
}
