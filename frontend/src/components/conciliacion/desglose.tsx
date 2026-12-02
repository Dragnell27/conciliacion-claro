"use client";

import { fecha } from "@/lib/cargas";
import { cent, type DiaConciliado } from "@/lib/conciliacion";
import { cn } from "@/lib/utils";

function Linea({ k, v, fuerte }: { k: string; v: string; fuerte?: boolean }) {
  return (
    <div className="flex justify-between gap-4 border-b border-dashed border-borde py-1.5 last:border-0">
      <span className={cn("min-w-0 break-words", fuerte ? "font-bold" : "text-tinta-2")}>{k}</span>
      <span className={cn("font-mono whitespace-nowrap tabular-nums", fuerte && "font-bold")}>{v}</span>
    </div>
  );
}

/** Desglose de una fila: de dónde sale cada cifra. */
export function Desglose({ d }: { d: DiaConciliado }) {
  return (
    <div className="@container">
    <div className="grid gap-6 p-4.5 text-sm @3xl:grid-cols-3">
      <div>
        <h3 className="mb-2 font-bold">Esperado</h3>
        <Linea k={`Ventas (${d.ventas.toLocaleString("es-EC")})`} v={cent(d.total)} />
        <Linea k="Base sin IVA" v={cent(d.base)} />
        <Linea k="IVA" v={cent(d.iva)} />
        <Linea k="Retención renta" v={cent(d.ret_renta)} />
        <Linea k="Retención IVA" v={cent(d.ret_iva)} />
        <Linea k="Crédito esperado" v={cent(d.esperado_credito)} fuerte />
        <p className="mt-2 text-xs text-tinta-2">Ventas de {d.dias_venta.map(fecha).join(", ")}.</p>
      </div>
      <div>
        <h3 className="mb-2 font-bold">Créditos del extracto</h3>
        {d.creditos.length === 0 && <p className="text-tinta-2">Ninguno.</p>}
        {d.creditos.map((c) => (
          <Linea key={c.asignacion + c.fila} k={`Asignación ${c.asignacion}`} v={cent(c.centavos)} />
        ))}
        {d.creditos.length > 0 && <Linea k="Total crédito" v={cent(d.credito)} fuerte />}
      </div>
      <div>
        <h3 className="mb-2 font-bold">Retenciones</h3>
        {d.retenciones.length === 0 && <p className="text-tinta-2">Ninguna registrada.</p>}
        {d.retenciones.map((r) => (
          <Linea key={r.id} k={`Nº ${r.numero}`} v={cent(r.centavos)} />
        ))}
        <Linea k="Retención esperada" v={cent(d.esperado_retencion)} />
        <Linea k="Diferencia" v={cent(d.diferencia)} fuerte />
      </div>
    </div>
    </div>
  );
}
