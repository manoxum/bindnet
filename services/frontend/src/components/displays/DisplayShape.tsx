import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

interface DisplayShapeProps {
  width?: number;
  height?: number;
  mobile?: boolean;
  className?: string;
  children?: ReactNode;
}

// Silhueta de um ecrã na proporção real (16:9 ou celular ao alto enquanto não
// se sabe). A altura vem de --tile, posta por quem a usa.
export function DisplayShape({ width, height, mobile, className, children }: DisplayShapeProps) {
  const ratio = width && height ? width / height : mobile ? 9 / 20 : 16 / 9;
  // O celular é estreito: um pouco mais alto para não se perder ao lado dos computadores.
  const size = ratio < 1 ? ratio * 1.2 : ratio;
  return (
    <span
      style={{ aspectRatio: ratio, width: `min(100%, calc(var(--tile) * ${size}))` }}
      className={cn("relative flex shrink-0 items-center justify-center border-2", mobile ? "rounded-md" : "rounded", className)}
    >
      {children}
    </span>
  );
}
