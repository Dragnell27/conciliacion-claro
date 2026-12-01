import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

// Todo estado lleva icono y texto además del color (WCAG 1.4.1).
const estilos = {
  ok: "bg-ok-fondo text-ok",
  proceso: "bg-proceso-fondo text-proceso",
  ajuste: "bg-ajuste-fondo text-ajuste",
  exc: "bg-exc-fondo text-exc",
  neutro: "bg-superficie-2 text-tinta-2",
} as const;

const iconos = { ok: "✓", proceso: "◔", ajuste: "⇄", exc: "!", neutro: "–" } as const;

export function Estado({ tipo, children }: { tipo: keyof typeof estilos; children: ReactNode }) {
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1 rounded-full py-0.5 pr-2.5 pl-2 text-xs font-bold whitespace-nowrap",
        estilos[tipo],
      )}
    >
      <span aria-hidden="true">{iconos[tipo]}</span>
      {children}
    </span>
  );
}
