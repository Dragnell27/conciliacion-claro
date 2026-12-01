import { cn } from "@/lib/utils";

export type EstadoDia = "ok" | "ajuste" | "exc" | "proceso";

const glifo: Record<EstadoDia, string> = { ok: "✓", ajuste: "⇄", exc: "!", proceso: "◔" };
const texto: Record<EstadoDia, string> = {
  ok: "conciliado",
  ajuste: "agrupado o con ajuste",
  exc: "con excepción",
  proceso: "por conciliar",
};
const color: Record<EstadoDia, string> = {
  ok: "bg-ok-fondo text-ok",
  ajuste: "bg-ajuste-fondo text-ajuste",
  exc: "border-exc bg-exc-fondo text-exc",
  proceso: "bg-proceso-fondo text-proceso",
};

type Props = {
  /** Estado de cada día del mes, por número de día. */
  estados: Record<number, EstadoDia>;
  /** Día de la semana en que cae el 1 (lunes = 0 ... domingo = 6). */
  primerDia: number;
  className?: string;
};

// Una celda por día con su estado: el elemento propio de Cuadre (docs/diseno/sistema-visual.md).
export function CalendarioMes({ estados, primerDia, className }: Props) {
  const dias = Object.keys(estados).length;
  return (
    <div className={cn("grid max-w-[420px] grid-cols-7 gap-1", className)}>
      {["L", "M", "X", "J", "V", "S", "D"].map((d) => (
        <div key={d} aria-hidden="true" className="pb-0.5 text-center text-xs text-tinta-2">
          {d}
        </div>
      ))}
      {Array.from({ length: primerDia }, (_, i) => (
        <div key={`v${i}`} aria-hidden="true" />
      ))}
      {Array.from({ length: dias }, (_, i) => {
        const d = i + 1;
        const e = estados[d];
        return (
          <div
            key={d}
            role="img"
            aria-label={`Día ${d}, ${texto[e]}`}
            className={cn("flex aspect-[1.15] flex-col items-center justify-center rounded-control border border-transparent text-xs leading-tight", color[e])}
          >
            <span aria-hidden="true" className="text-sm font-bold">
              {glifo[e]}
            </span>
            <span aria-hidden="true" className="font-mono text-[11px]">
              {d}
            </span>
          </div>
        );
      })}
    </div>
  );
}
