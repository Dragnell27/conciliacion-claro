"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, type FormEvent } from "react";
import { Button } from "@/components/ui/button";
import { apiDelete, apiGet, apiPost, ApiRequestError } from "@/lib/api";
import { fecha } from "@/lib/cargas";
import { avisoError, entrada, panel, panelTitulo, td, th } from "@/lib/estilos";
import { cn } from "@/lib/utils";

type Feriado = { fecha: string; nombre: string };

const diaSemana = new Intl.DateTimeFormat("es-EC", { weekday: "long", timeZone: "UTC" });

// Calendario de feriados de Ecuador. Un día no hábil agrupa sus ventas hasta el siguiente hábil,
// así que un feriado mal cargado cambia toda la conciliación de esa semana.
export function Feriados({ editable }: { editable: boolean }) {
  const cliente = useQueryClient();
  const [anio, setAnio] = useState(new Date().getFullYear());
  const [nuevo, setNuevo] = useState({ fecha: "", nombre: "" });
  const [errores, setErrores] = useState<Record<string, string>>({});

  const lista = useQuery({ queryKey: ["feriados", anio], queryFn: () => apiGet<{ feriados: Feriado[] }>(`/feriados?anio=${anio}`) });
  const refrescar = () => cliente.invalidateQueries({ queryKey: ["feriados"] });
  const guardar = useMutation({
    mutationFn: () => apiPost("/feriados", nuevo),
    onSuccess: () => {
      setNuevo({ fecha: "", nombre: "" });
      setErrores({});
      refrescar();
    },
    onError: (e) => setErrores(e instanceof ApiRequestError ? e.campos : {}),
  });
  const quitar = useMutation({ mutationFn: (f: string) => apiDelete(`/feriados/${f}`), onSuccess: refrescar });

  function enviar(e: FormEvent) {
    e.preventDefault();
    guardar.mutate();
  }

  return (
    <section aria-labelledby="t-feriados" className={cn(panel, "mt-4.5")}>
      <header className="flex flex-wrap items-center justify-between gap-3 border-b border-borde px-4.5 py-3.5">
        <h2 id="t-feriados" className="text-base font-bold">
          Feriados de Ecuador
        </h2>
        <div className="flex items-center gap-2">
          <Button onClick={() => setAnio(anio - 1)} aria-label="Año anterior">
            ‹
          </Button>
          <span className="font-mono tabular-nums">{anio}</span>
          <Button onClick={() => setAnio(anio + 1)} aria-label="Año siguiente">
            ›
          </Button>
        </div>
      </header>
      <p className="px-4.5 pt-3.5 text-sm text-tinta-2">
        Completa el año desde el decreto oficial: los feriados de Ecuador pueden trasladarse. Las ventas de un feriado se pagan con las del
        siguiente día hábil.
      </p>
      {lista.isError && <p role="alert" className={cn(avisoError, "m-4.5")}>{lista.error.message}</p>}
      {lista.isSuccess && lista.data.feriados.length === 0 && <p className={cn(panelTitulo, "border-0 font-normal text-exc")}>No hay feriados cargados para {anio}.</p>}
      {lista.isSuccess && lista.data.feriados.length > 0 && (
        <div className="overflow-auto p-4.5 pt-3">
          <table className="w-full border-separate border-spacing-0 text-sm">
            <thead>
              <tr>
                <th scope="col" className={th}>Fecha</th>
                <th scope="col" className={th}>Día</th>
                <th scope="col" className={th}>Nombre</th>
                {editable && <th scope="col" className={th}><span className="sr-only">Acciones</span></th>}
              </tr>
            </thead>
            <tbody>
              {lista.data.feriados.map((f) => (
                <tr key={f.fecha}>
                  <td className={cn(td, "font-mono tabular-nums")}>{fecha(f.fecha)}</td>
                  <td className={cn(td, "text-tinta-2 first-letter:uppercase")}>{diaSemana.format(new Date(f.fecha + "T00:00:00Z"))}</td>
                  <td className={td}>{f.nombre}</td>
                  {editable && (
                    <td className={cn(td, "text-right")}>
                      <button
                        type="button"
                        disabled={quitar.isPending}
                        onClick={() => window.confirm(`¿Quitar el feriado del ${fecha(f.fecha)}? Cambia la conciliación de esa semana.`) && quitar.mutate(f.fecha)}
                        className="text-exc underline underline-offset-2"
                      >
                        Quitar<span className="sr-only"> {f.nombre}</span>
                      </button>
                    </td>
                  )}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {editable && (
        <form onSubmit={enviar} noValidate className="flex flex-wrap items-end gap-3 border-t border-borde p-4.5">
          <div>
            <label htmlFor="feriado-fecha" className="mb-1 block text-sm font-medium">Fecha</label>
            <input id="feriado-fecha" name="fecha" type="date" value={nuevo.fecha} onChange={(e) => setNuevo({ ...nuevo, fecha: e.target.value })} className={entrada} />
            {errores.fecha && <p className="mt-1 text-xs text-exc">{errores.fecha}</p>}
          </div>
          <div className="min-w-60 flex-1">
            <label htmlFor="feriado-nombre" className="mb-1 block text-sm font-medium">Nombre</label>
            <input id="feriado-nombre" name="nombre" autoComplete="off" placeholder="Ej.: Batalla de Pichincha…" value={nuevo.nombre} onChange={(e) => setNuevo({ ...nuevo, nombre: e.target.value })} className={entrada} />
            {errores.nombre && <p className="mt-1 text-xs text-exc">{errores.nombre}</p>}
          </div>
          <Button type="submit" disabled={guardar.isPending}>Agregar feriado</Button>
          {(guardar.isError || quitar.isError) && !Object.keys(errores).length && (
            <p role="alert" className={cn(avisoError, "w-full")}>{(guardar.error ?? quitar.error)?.message}</p>
          )}
        </form>
      )}
    </section>
  );
}
