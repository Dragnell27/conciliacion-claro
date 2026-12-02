"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { DetalleLote } from "@/components/cargas/detalle-lote";
import { ZonaCarga } from "@/components/cargas/zona-carga";
import { Estado } from "@/components/ui/estado";
import { apiGet, apiPost, apiSubir } from "@/lib/api";
import type { Banco } from "@/lib/bancos";
import { entero, fecha, fechaHora, FUENTES, type Detalle, type Fuente, type Lote } from "@/lib/cargas";
import { puede, useYo } from "@/lib/sesion";
import { cn } from "@/lib/utils";

const ESTADO_LOTE = {
  borrador: <Estado tipo="proceso">En revisión</Estado>,
  confirmado: <Estado tipo="ok">Confirmado</Estado>,
  descartado: <Estado tipo="neutro">Descartado</Estado>,
};

export default function Cargas() {
  const cliente = useQueryClient();
  const yo = useYo();
  const puedeCargar = puede(yo.data, "cargas.cargar");
  const [elegido, setElegido] = useState("");
  const [loteId, setLoteId] = useState<string | null>(null);
  const [errores, setErrores] = useState<Partial<Record<Fuente, string>>>({});

  const bancos = useQuery({ queryKey: ["bancos"], queryFn: () => apiGet<{ bancos: Banco[] }>("/bancos") });
  const activos = bancos.data?.bancos.filter((b) => b.activo) ?? [];
  const bancoId = elegido || activos[0]?.id || "";

  const lotes = useQuery({
    queryKey: ["lotes", bancoId],
    queryFn: () => apiGet<{ lotes: Lote[] }>(`/cargas?banco_id=${encodeURIComponent(bancoId)}`),
    enabled: !!bancoId,
  });
  const detalle = useQuery({
    queryKey: ["lote", loteId],
    queryFn: () => apiGet<Detalle>(`/cargas/${loteId}`),
    enabled: !!loteId,
  });

  const subir = useMutation({
    mutationFn: ({ fuente, archivo }: { fuente: Fuente; archivo: File }) => {
      const form = new FormData();
      form.set("banco_id", bancoId);
      form.set("fuente", fuente);
      form.set("archivo", archivo);
      return apiSubir<Detalle>("/cargas", form);
    },
    onMutate: ({ fuente }) => setErrores((e) => ({ ...e, [fuente]: undefined })),
    onSuccess: (d) => {
      cliente.setQueryData(["lote", d.id], d);
      setLoteId(d.id);
      cliente.invalidateQueries({ queryKey: ["lotes", bancoId] });
    },
    onError: (e, { fuente }) => setErrores((x) => ({ ...x, [fuente]: e.message })),
  });

  const resolver = useMutation({
    mutationFn: (accion: "confirmar" | "descartar") => apiPost(`/cargas/${loteId}/${accion}`),
    onSettled: () => {
      cliente.invalidateQueries({ queryKey: ["lote", loteId] });
      cliente.invalidateQueries({ queryKey: ["lotes", bancoId] });
    },
  });

  function descartar() {
    if (window.confirm("¿Descartar este lote? Se borran sus filas y el archivo original. Esta acción no se puede deshacer.")) {
      resolver.mutate("descartar");
    }
  }

  return (
    <>
      <header className="mb-5.5 flex flex-wrap items-end justify-between gap-6">
        <div>
          <h1 className="text-[28px] leading-tight font-bold tracking-tight">Cargas</h1>
          <p className="mt-1.5 max-w-[62ch] text-tinta-2">
            Sube cada fuente por banco. Antes de confirmar, revisas qué se leyó, qué se omitió y qué falló.
          </p>
        </div>
        <div>
          <label htmlFor="banco" className="mb-1 block text-xs font-medium text-tinta-2">
            Banco
          </label>
          <select
            id="banco"
            value={bancoId}
            onChange={(e) => {
              setElegido(e.target.value);
              setLoteId(null);
            }}
            className="min-h-9 rounded-control border border-borde bg-superficie px-2.5 py-2"
          >
            {activos.map((b) => (
              <option key={b.id} value={b.id}>
                {b.nombre}
              </option>
            ))}
          </select>
        </div>
      </header>

      {bancos.isError && (
        <p role="alert" className="mb-4 text-exc">
          {bancos.error.message}
        </p>
      )}

      {puedeCargar ? (
        <div className="mb-4.5 grid grid-cols-3 gap-4.5 max-xl:grid-cols-1">
          {(Object.keys(FUENTES) as Fuente[]).map((f) => (
            <ZonaCarga
              key={f}
              id={`archivo-${f}`}
              titulo={FUENTES[f].titulo}
              ayuda={FUENTES[f].ayuda}
              deshabilitada={!bancoId || subir.isPending}
              subiendo={subir.isPending && subir.variables?.fuente === f}
              error={errores[f]}
              onArchivo={(archivo) => subir.mutate({ fuente: f, archivo })}
            />
          ))}
        </div>
      ) : (
        <p className="mb-4.5 text-tinta-2">Tu rol puede revisar las cargas pero no subir archivos.</p>
      )}

      <div aria-live="polite">
        {resolver.isError && (
          <p role="alert" className="mb-4 rounded-control border border-exc bg-exc-fondo px-3 py-2.5 font-medium text-exc">
            {resolver.error.message}
          </p>
        )}
        {loteId && detalle.isPending && <p className="mb-4 text-tinta-2">Cargando el lote…</p>}
        {detalle.isSuccess && loteId && (
          <div className="mb-4.5">
            <DetalleLote
              lote={detalle.data}
              puedeCargar={puedeCargar}
              ocupado={resolver.isPending}
              onConfirmar={() => resolver.mutate("confirmar")}
              onDescartar={descartar}
            />
          </div>
        )}
      </div>

      <section aria-labelledby="t-recientes" className="rounded-panel border border-borde bg-superficie">
        <h2 id="t-recientes" className="border-b border-borde px-4.5 py-3.5 text-base font-bold">
          Cargas recientes
        </h2>
        {lotes.isSuccess && lotes.data.lotes.length === 0 && (
          <p className="p-4.5 text-tinta-2">Todavía no hay cargas para este banco. Sube el RCC o el extracto para empezar.</p>
        )}
        {lotes.isSuccess && lotes.data.lotes.length > 0 && (
          <div className="overflow-auto">
            <table className="w-full border-separate border-spacing-0 text-sm">
              <thead>
                <tr>
                  {["Archivo", "Fuente", "Fechas", "Filas", "Estado", "Cargado"].map((t, i) => (
                    <th key={t} scope="col" className={cn("h-[34px] border-b border-borde bg-superficie-2 px-3.5 text-left text-xs font-bold whitespace-nowrap text-tinta-2", i === 3 && "text-right")}>
                      {t}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {lotes.data.lotes.map((l) => (
                  <tr key={l.id} className={cn("hover:bg-superficie-2", l.id === loteId && "bg-superficie-2")}>
                    <td className="h-10 border-b border-borde px-3.5">
                      <button type="button" onClick={() => setLoteId(l.id)} className="max-w-72 truncate text-left font-medium underline underline-offset-2">
                        {l.nombre_archivo}
                      </button>
                    </td>
                    <td className="h-10 border-b border-borde px-3.5 whitespace-nowrap">{{ rcc: "RCC", extracto: "Extracto", mayor: "Mayor SAP" }[l.fuente]}</td>
                    <td className="h-10 border-b border-borde px-3.5 whitespace-nowrap">
                      {l.fecha_desde ? `${fecha(l.fecha_desde)} a ${fecha(l.fecha_hasta)}` : "-"}
                    </td>
                    <td className="h-10 border-b border-borde px-3.5 text-right font-mono tabular-nums">{entero(l.filas_validas)}</td>
                    <td className="h-10 border-b border-borde px-3.5">{l.filas_error > 0 && l.estado === "borrador" ? <Estado tipo="exc">Con errores</Estado> : ESTADO_LOTE[l.estado]}</td>
                    <td className="h-10 border-b border-borde px-3.5 whitespace-nowrap text-tinta-2">
                      {fechaHora(l.cargado_en)}, {l.cargado_por}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </>
  );
}
