"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRouter, useSearchParams } from "next/navigation";
import { useState } from "react";
import { Desglose } from "@/components/conciliacion/desglose";
import { useBancoMes } from "@/components/selector-banco-mes";
import { Button } from "@/components/ui/button";
import { Estado } from "@/components/ui/estado";
import { apiGet, apiPost } from "@/lib/api";
import { fecha, fechaHora, PRODUCTO } from "@/lib/cargas";
import { cent, type DetalleExcepcion, type Excepcion } from "@/lib/conciliacion";
import { avisoError, entrada, num, panel, panelTitulo, td, th, titulo } from "@/lib/estilos";
import { puede, useYo } from "@/lib/sesion";
import { cn } from "@/lib/utils";

const FILTROS = [
  { valor: "abierta", texto: "Abiertas" },
  { valor: "resuelta", texto: "Resueltas" },
  { valor: "", texto: "Todas" },
];

function Detalle({ id, puedeGestionar }: { id: string; puedeGestionar: boolean }) {
  const cliente = useQueryClient();
  const [texto, setTexto] = useState("");
  const d = useQuery({ queryKey: ["excepcion", id], queryFn: () => apiGet<DetalleExcepcion>(`/excepciones/${id}`) });
  const refrescar = () => {
    cliente.invalidateQueries({ queryKey: ["excepcion", id] });
    cliente.invalidateQueries({ queryKey: ["excepciones"] });
  };
  const accion = useMutation({
    mutationFn: (a: "comentarios" | "resolver" | "tomar") => apiPost(`/excepciones/${id}/${a}`, a === "tomar" ? {} : { texto }),
    onSuccess: (_, a) => {
      if (a !== "tomar") setTexto("");
      refrescar();
    },
  });

  if (d.isPending) return <p className="p-4.5 text-tinta-2">Cargando…</p>;
  if (d.isError) return <p role="alert" className={cn(avisoError, "m-4.5")}>{d.error.message}</p>;
  const x = d.data;
  const abierta = x.estado === "abierta";

  return (
    <div>
      <header className="flex flex-wrap items-center justify-between gap-3 border-b border-borde px-4.5 py-3.5">
        <h2 className="text-base font-bold">
          {x.motivo}: {PRODUCTO[x.producto]}, {fecha(x.fecha_pago)}
        </h2>
        <Estado tipo={abierta ? "exc" : "ok"}>{abierta ? "Abierta" : "Resuelta"}</Estado>
      </header>
      {x.dia ? <Desglose d={x.dia} /> : <p className="p-4.5 text-tinta-2">No hay desglose: concilia el mes otra vez.</p>}

      <div className="border-t border-borde p-4.5">
        <p className="mb-3 text-sm text-tinta-2">
          {x.responsable ? `Responsable: ${x.responsable}.` : "Sin responsable."}
          {x.resuelta_en && ` Resuelta el ${fechaHora(x.resuelta_en)}${x.resuelta_por ? ` por ${x.resuelta_por}` : " al conciliar"}.`}
        </p>
        <h3 className="mb-2.5 font-bold">Historial</h3>
        <ol className="mb-4 flex flex-col gap-3">
          {x.comentarios.map((c, i) => (
            <li key={i} className="border-l-[3px] border-borde pl-3.5">
              <div className="text-xs text-tinta-2">
                {c.autor ?? "Sistema"}, {fechaHora(c.creado_en)}
              </div>
              <p className="max-w-[72ch]">{c.texto}</p>
            </li>
          ))}
        </ol>

        {puedeGestionar && (
          <>
            {accion.isError && <p role="alert" className={cn(avisoError, "mb-3")}>{accion.error.message}</p>}
            <label htmlFor="comentario" className="mb-1 block font-medium">
              Comentario
            </label>
            <textarea
              id="comentario"
              name="comentario"
              rows={3}
              autoComplete="off"
              value={texto}
              onChange={(e) => setTexto(e.target.value)}
              placeholder="Ej.: Se pidió el PDF de la retención al banco…"
              className={entrada}
            />
            <div className="mt-3 flex flex-wrap gap-2">
              {abierta && (
                <Button variant="primario" disabled={!texto.trim() || accion.isPending} onClick={() => accion.mutate("resolver")}>
                  Resolver excepción
                </Button>
              )}
              <Button disabled={!texto.trim() || accion.isPending} onClick={() => accion.mutate("comentarios")}>
                Guardar comentario
              </Button>
              {abierta && !x.responsable && (
                <Button disabled={accion.isPending} onClick={() => accion.mutate("tomar")}>
                  Tomarla yo
                </Button>
              )}
            </div>
            <p className="mt-2 text-xs text-tinta-2">
              Para resolver hay que dejar escrito qué se hizo. Si al conciliar otra vez la diferencia cambia, la excepción se reabre sola.
            </p>
          </>
        )}
      </div>
    </div>
  );
}

export default function Excepciones() {
  const router = useRouter();
  const params = useSearchParams();
  const yo = useYo();
  const { bancoId } = useBancoMes();
  const estado = params.get("estado") ?? "abierta";
  const elegida = params.get("id");

  const lista = useQuery({
    queryKey: ["excepciones", bancoId, estado],
    queryFn: () => apiGet<{ excepciones: Excepcion[] }>(`/excepciones?banco_id=${encodeURIComponent(bancoId)}&estado=${estado}`),
    enabled: !!bancoId,
  });

  function ir(cambios: Record<string, string | null>) {
    const p = new URLSearchParams(params);
    for (const [k, v] of Object.entries(cambios)) {
      if (v === null) p.delete(k);
      else p.set(k, v);
    }
    router.replace(`?${p.toString()}`);
  }

  const filas = lista.data?.excepciones ?? [];

  return (
    <>
      <header className="mb-5.5 flex flex-wrap items-end justify-between gap-6">
        <div>
          <h1 className={titulo}>Excepciones</h1>
          <p className="mt-1.5 max-w-[62ch] text-tinta-2">Elige una para ver qué pasó y dejar constancia de lo que se hizo.</p>
        </div>
        <div role="group" aria-label="Filtro por estado" className="inline-flex overflow-hidden rounded-control border border-borde bg-superficie">
          {FILTROS.map((f) => (
            <button
              key={f.texto}
              type="button"
              aria-pressed={estado === f.valor}
              onClick={() => ir({ estado: f.valor, id: null })}
              className={cn("px-3 py-1.5 text-sm hover:bg-superficie-2", estado === f.valor && "bg-primario font-bold text-sobre-primario hover:bg-primario")}
            >
              {f.texto}
            </button>
          ))}
        </div>
      </header>

      {lista.isError && <p role="alert" className={avisoError}>{lista.error.message}</p>}
      {lista.isSuccess && filas.length === 0 && (
        <section className={cn(panel, "p-6")}>
          <h2 className="mb-1 text-base font-bold">{estado === "abierta" ? "Sin excepciones abiertas" : "No hay excepciones con este filtro"}</h2>
          <p className="text-tinta-2">
            {estado === "abierta" ? "Todo lo conciliado cuadra dentro de la tolerancia." : "Cambia el filtro para ver las demás."}
          </p>
        </section>
      )}

      {filas.length > 0 && (
        <div className="grid grid-cols-[1.2fr_1fr] items-start gap-4.5 max-xl:grid-cols-1">
          <section aria-label="Lista de excepciones" className={panel}>
            <div className="max-h-[75vh] overflow-auto">
              <table className="w-full border-separate border-spacing-0 text-sm">
                <thead className="sticky top-0">
                  <tr>
                    <th scope="col" className={th}>Pago</th>
                    <th scope="col" className={th}>Qué pasó</th>
                    <th scope="col" className={cn(th, "text-right")}>Diferencia</th>
                    <th scope="col" className={th}>Responsable</th>
                  </tr>
                </thead>
                <tbody>
                  {filas.map((x) => (
                    <tr key={x.id} className={cn("hover:bg-superficie-2", elegida === x.id && "bg-superficie-2")}>
                      <td className={cn(td, "font-mono tabular-nums")}>{fecha(x.fecha_pago).slice(0, 5)}</td>
                      <td className={td}>
                        <button type="button" onClick={() => ir({ id: x.id })} className="text-left">
                          <strong className="underline underline-offset-2">{x.motivo}</strong>
                          <span className="block text-xs text-tinta-2">
                            {PRODUCTO[x.producto]}
                            {x.estado === "resuelta" && ", resuelta"}
                          </span>
                        </button>
                      </td>
                      <td className={cn(td, num, x.estado === "abierta" ? "font-bold text-exc" : "text-tinta-2")}>{cent(x.diferencia)}</td>
                      <td className={cn(td, "text-tinta-2")}>{x.responsable ?? "Sin asignar"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </section>

          <aside aria-label="Detalle de la excepción" className={cn(panel, "sticky top-5")}>
            {elegida ? (
              <Detalle key={elegida} id={elegida} puedeGestionar={puede(yo.data, "excepciones.gestionar")} />
            ) : (
              <p className={cn(panelTitulo, "border-0 font-normal text-tinta-2")}>Elige una excepción de la lista.</p>
            )}
          </aside>
        </div>
      )}
    </>
  );
}
