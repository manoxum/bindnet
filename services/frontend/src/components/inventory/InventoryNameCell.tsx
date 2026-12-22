import { useState } from "react";
import { Check, Pencil } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

interface InventoryNameCellProps {
  name: string;
  fallback: string;
  onSave: (name: string) => void;
}

// Nome amigável editável no próprio lugar da tabela.
export function InventoryNameCell({ name, fallback, onSave }: InventoryNameCellProps) {
  const [editing, setEditing] = useState(false);
  const [value, setValue] = useState(name);

  if (editing) {
    return (
      <form
        className="flex items-center gap-1"
        onSubmit={(event) => {
          event.preventDefault();
          onSave(value.trim());
          setEditing(false);
        }}
      >
        <Input autoFocus value={value} maxLength={80} onChange={(e) => setValue(e.target.value)} className="h-8" />
        <Button type="submit" size="icon" variant="ghost" aria-label="Guardar nome">
          <Check className="h-4 w-4" />
        </Button>
      </form>
    );
  }
  return (
    <button
      type="button"
      className="group flex items-center gap-2 text-left"
      onClick={() => {
        setValue(name);
        setEditing(true);
      }}
    >
      <span className={name ? "font-medium" : "text-muted-foreground"}>{name || fallback}</span>
      <Pencil className="h-3.5 w-3.5 opacity-0 transition-opacity group-hover:opacity-60" />
    </button>
  );
}
