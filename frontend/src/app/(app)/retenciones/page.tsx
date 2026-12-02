"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, type FormEvent } from "react";
import { SelectorBancoMes, useBancoMes } from "@/components/selector-banco-mes";
import { Button } from "@/components/ui/button";
import { apiDelete, apiGet, apiPost, apiSubir, ApiRequestError } from "@/lib/api";
import { fecha, PRODUCTO, type ErrorFila } from "@/lib/cargas";
import { cent, nombreMes } from "@/lib/conciliacion";
import { avisoError, entrada, num, panel, panelTitulo, td, th, titulo } from "@/lib/estilos";
import { puede, useYo } from "@/lib/sesion";
import { cn } from "@/lib/utils";

type Retencion = {
  id: string;
  numero: string;
  fecha: string;
  producto: string | null;
  base: number | null;
  valor: number;
  registrado_por: string;
};

const VACIO = { numero: "", fecha: "", producto: "", base: "", valor: "" };

export default function Retenciones() {
  const cliente = useQueryClient();
  const yo = useYo();
  const { bancoId, mes } = useBancoMes();
  const puedeRegistrar = puede(yo.data, "retenciones.registrar");
  const [v, setV] = useState(VACIO);
  const [errores, setErrores] = useState<Record<string, string>>({});
  const [filasMalas, setFilasMalas] = useState<ErrorFila[]>([]);
  const [aviso, setAviso] = useState("");

  const lista = useQuery({
    queryKey: ["retenciones", bancoId, mes],
    queryFn: () => apiGet<{ retenciones: Retencion[] }>(`/retenciones?banco_id=${encodeURIComponent(bancoId)}&mes=${mes}`),
    enabled: !!bancoId,
  });
  const refrescar = () => cliente.invalidateQueries({ queryKey: ["retenciones", bancoId] });

  const registrar = useMutation({
    mutationFn: () => apiPost("/retenciones", { banco_id: bancoId, ...v, base: v.base || null }),
    onSuccess: () => {
      setV({ ...VACIO, fecha: v.fecha });
      setErrores({});
      setAviso(`Retención ${v.numero} registrada.`);
      refrescar();
    },
    onError: (e) => setErrores(e instanceof ApiRequestError ? e.campos : {}),
  });

  const importar = useMutation({
    mutationFn: (archivo: File) => {
      const form = new FormData();
      form.set("banco_id", bancoId);
      form.set("archivo", archivo);
      return apiSubir<{ registradas: number }>("/retenciones/importar", form);
    },
    onMutate: () => setFilasMalas([]),
    onSuccess: (r) => {
      setAviso(`${r.registradas} retenciones registradas desde la planilla.`);
      refrescar();
    },
    onError: (e) => setFilasMalas(e instanceof ApiRequestError ? e.filas : []),
  });

  const borrar = useMutation({ mutationFn: (id: string) => apiDelete(`/retenciones/${id}`), onSuccess: refrescar });

  function enviar(e: FormEvent) {
    e.preventDefault();
    setAviso("");
    registrar.mutate();
  }

  const campo = (k: keyof typeof VACIO) => ({
    id: k,
    name: k,
    autoComplete: "off",
    value: v[k],
    "aria-invalid": !!errores[k],
    onChange: (e: { target: { value: string } }) => setV((p) => ({ ...p, [k]: e.target.value })),
  });
  const total = (lista.data?.retenciones ?? []).reduce((s, r) => s + r.valor, 0);

  return (
    <>
      <header className="mb-5.5 flex flex-wrap items-end justify-between gap-6">
        <div>
          <h1 className={titulo}>Retenciones</h1>
          <p className="mt-1.5 max-w-[62ch] text-tinta-2">
            Registra cada comprobante con la fecha del crédito al que corresponde. Si no indicas el producto, se asocia por valor al conciliar.
          </p>
        </div>
        <SelectorBancoMes />
      </header>

      <div aria-live="polite">{aviso && <p role="status" className="mb-4 rounded-control border border-ok bg-ok-fondo px-3 py-2.5 font-medium text-ok">{aviso}</p>}</div>

      {puedeRegistrar && (
        <div className="mb-4.5 grid grid-cols-[2fr_1fr] gap-4.5 max-lg:grid-cols-1">
          <form onSubmit={enviar} noValidate className={panel} aria-labelledby="t-nueva">
            <h2 id="t-nueva" className={panelTitulo}>Registrar a mano</h2>
            <div className="grid grid-cols-5 gap-3 p-4.5 max-lg:grid-cols-2">
              {(
                [
                  ["numero", "Número", "Ej.: 001-001-000000123…"],
                  ["fecha", "Fecha del crédito", ""],
                  ["base", "Base (opcional)", "Ej.: 1.560,95…"],
                  ["valor", "Valor retenido", "Ej.: 96,69…"],
                ] as const
              ).map(([k, etiqueta, ph]) => (
                <div key={k}>
                  <label htmlFor={k} className="mb-1 block text-sm font-medium">
                    {etiqueta}
                  </label>
                  <input {...campo(k)} type={k === "fecha" ? "date" : "text"} inputMode={k === "base" || k === "valor" ? "decimal" : undefined} placeholder={ph || undefined} spellCheck={false} className={cn(entrada, k !== "fecha" && "font-mono")} />
                  {errores[k] && <p className="mt-1 text-xs text-exc">{errores[k]}</p>}
                </div>
              ))}
              <div>
                <label htmlFor="producto" className="mb-1 block text-sm font-medium">
                  Producto
                </label>
                <select id="producto" name="producto" value={v.producto} onChange={(e) => setV((p) => ({ ...p, producto: e.target.value }))} className={entrada}>
                  <option value="">Asociar por valor</option>
                  <option value="tiempo_aire">Tiempo aire</option>
                  <option value="paquetes">Paquetes</option>
                </select>
              </div>
            </div>
            <div className="px-4.5 pb-4.5">
              {registrar.isError && !Object.keys(errores).length && <p role="alert" className={cn(avisoError, "mb-3")}>{registrar.error.message}</p>}
              <Button type="submit" variant="primario" disabled={registrar.isPending || !bancoId}>
                {registrar.isPending ? "Registrando…" : "Registrar retención"}
              </Button>
            </div>
          </form>

          <section className={panel} aria-labelledby="t-planilla">
            <h2 id="t-planilla" className={panelTitulo}>Importar planilla</h2>
            <div className="p-4.5">
              <p className="mb-3 text-sm text-tinta-2">
                Columnas: Número, Fecha, Producto (opcional), Base (opcional) y Valor. Si una fila tiene error, no se registra ninguna.
              </p>
              <input
                id="planilla"
                type="file"
                accept=".csv,.txt,.xlsx"
                className="sr-only"
                disabled={importar.isPending || !bancoId}
                onChange={(e) => {
                  const f = e.target.files?.[0];
                  setAviso("");
                  if (f) importar.mutate(f);
                  e.target.value = "";
                }}
              />
              <label htmlFor="planilla" className="inline-flex min-h-9 cursor-pointer items-center rounded-control border border-borde bg-superficie px-3.5 py-2 text-sm font-medium hover:border-tinta-2">
                {importar.isPending ? "Importando…" : "Elegir planilla"}
              </label>
              {importar.isError && <p role="alert" className={cn(avisoError, "mt-3")}>{importar.error.message}</p>}
              {filasMalas.length > 0 && (
                <ul className="mt-2 max-h-40 overflow-auto text-sm text-exc">
                  {filasMalas.map((e, i) => (
                    <li key={i}>
                      Fila {e.fila}, {e.columna}: {e.mensaje}
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </section>
        </div>
      )}

      <section className={panel} aria-labelledby="t-lista">
        <h2 id="t-lista" className={panelTitulo}>
          Retenciones de {nombreMes(mes)}
          {lista.data && lista.data.retenciones.length > 0 && <span className="ml-2 font-normal text-tinta-2">({lista.data.retenciones.length}, USD {cent(total)})</span>}
        </h2>
        {borrar.isError && <p role="alert" className={cn(avisoError, "m-4.5")}>{borrar.error.message}</p>}
        {lista.isSuccess && lista.data.retenciones.length === 0 && <p className="p-4.5 text-tinta-2">No hay retenciones registradas en este mes.</p>}
        {lista.isSuccess && lista.data.retenciones.length > 0 && (
          <div className="max-h-[60vh] overflow-auto">
            <table className="w-full border-separate border-spacing-0 text-sm">
              <thead className="sticky top-0">
                <tr>
                  <th scope="col" className={th}>Fecha</th>
                  <th scope="col" className={th}>Número</th>
                  <th scope="col" className={th}>Producto</th>
                  <th scope="col" className={cn(th, "text-right")}>Base</th>
                  <th scope="col" className={cn(th, "text-right")}>Valor</th>
                  <th scope="col" className={th}>Registrada por</th>
                  {puedeRegistrar && <th scope="col" className={th}><span className="sr-only">Acciones</span></th>}
                </tr>
              </thead>
              <tbody>
                {lista.data.retenciones.map((r) => (
                  <tr key={r.id} className="hover:bg-superficie-2">
                    <td className={cn(td, "font-mono tabular-nums")}>{fecha(r.fecha)}</td>
                    <td className={cn(td, "font-mono")}>{r.numero}</td>
                    <td className={cn(td, !r.producto && "text-tinta-2")}>{r.producto ? PRODUCTO[r.producto] : "Por valor"}</td>
                    <td className={cn(td, num)}>{r.base === null ? "" : cent(r.base)}</td>
                    <td className={cn(td, num)}>{cent(r.valor)}</td>
                    <td className={cn(td, "text-tinta-2")}>{r.registrado_por}</td>
                    {puedeRegistrar && (
                      <td className={cn(td, "text-right")}>
                        <button
                          type="button"
                          disabled={borrar.isPending}
                          onClick={() => window.confirm(`¿Eliminar la retención ${r.numero}? Queda registrado en la auditoría.`) && borrar.mutate(r.id)}
                          className="text-sm text-exc underline underline-offset-2"
                        >
                          Eliminar<span className="sr-only"> {r.numero}</span>
                        </button>
                      </td>
                    )}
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
