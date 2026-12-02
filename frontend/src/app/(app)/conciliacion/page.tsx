"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Fragment, useState } from "react";
import { Desglose } from "@/components/conciliacion/desglose";
import { SelectorBancoMes, useBancoMes } from "@/components/selector-banco-mes";
import { Button } from "@/components/ui/button";
import { Estado } from "@/components/ui/estado";
import { apiGet, apiPost, ApiRequestError } from "@/lib/api";
import { fecha, fechaHora, PRODUCTO } from "@/lib/cargas";
import { cent, ESTADO_DIA, estadoVisible, nombreMes, rangoDias, useAceptadas, type Foto } from "@/lib/conciliacion";
import { avisoError, num, panel, td, th, titulo } from "@/lib/estilos";
import { puede, useYo } from "@/lib/sesion";
import { cn } from "@/lib/utils";

function Cifra({ valor, etiqueta, alerta }: { valor: string; etiqueta: string; alerta?: boolean }) {
  return (
    <div className="flex flex-col gap-0.5">
      <span className={cn("font-mono text-xl tabular-nums", alerta && "text-exc")}>{valor}</span>
      <span className="text-xs text-tinta-2">{etiqueta}</span>
    </div>
  );
}



export default function Conciliacion() {
  const cliente = useQueryClient();
  const yo = useYo();
  const { bancoId, mes } = useBancoMes();
  const [abierta, setAbierta] = useState<string | null>(null);

  const foto = useQuery({
    queryKey: ["conciliacion", bancoId, mes],
    queryFn: () => apiGet<Foto>(`/conciliacion?banco_id=${encodeURIComponent(bancoId)}&mes=${mes}`),
    enabled: !!bancoId,
    retry: false,
  });
  const sinConciliar = foto.error instanceof ApiRequestError && foto.error.status === 404;

  const ejecutar = useMutation({
    mutationFn: () => apiPost<Foto>("/conciliacion/ejecutar", { banco_id: bancoId, mes }),
    onSuccess: (f) => {
      cliente.setQueryData(["conciliacion", bancoId, mes], f);
      cliente.invalidateQueries({ queryKey: ["excepciones"] });
    },
  });

  const dias = foto.data?.dias ?? [];
  const suma = (k: "total" | "credito" | "retencion" | "diferencia") => dias.reduce((s, d) => s + d[k], 0);
  const aceptadas = useAceptadas(bancoId);
  const conteo = (e: string) => dias.filter((d) => estadoVisible(d, aceptadas) === e).length;
  const sinAsignar = (foto.data?.sin_asignar.creditos.length ?? 0) + (foto.data?.sin_asignar.retenciones.length ?? 0);

  return (
    <>
      <header className="mb-5.5 flex flex-wrap items-end justify-between gap-6">
        <div>
          <h1 className={titulo}>Conciliación</h1>
          <p className="mt-1.5 max-w-[62ch] text-tinta-2">
            Ventas menos crédito menos retención debe dar cero. La diferencia es la columna que decide.
          </p>
        </div>
        <div className="flex flex-wrap items-end gap-3">
          <SelectorBancoMes />
          {puede(yo.data, "conciliacion.ejecutar") && (
            <Button variant="primario" disabled={!bancoId || ejecutar.isPending} onClick={() => ejecutar.mutate()}>
              {ejecutar.isPending ? "Conciliando…" : `Conciliar ${nombreMes(mes)}`}
            </Button>
          )}
        </div>
      </header>

      <div aria-live="polite">
        {ejecutar.isError && <p role="alert" className={cn(avisoError, "mb-4")}>{ejecutar.error.message}</p>}
        {ejecutar.isSuccess && (
          <p role="status" className="mb-4 rounded-control border border-ok bg-ok-fondo px-3 py-2.5 font-medium text-ok">
            Conciliación de {nombreMes(mes)} actualizada. Las excepciones nuevas ya están en la bandeja.
          </p>
        )}
      </div>

      {foto.isPending && bancoId && <p className="text-tinta-2">Cargando…</p>}
      {sinConciliar && (
        <section className={cn(panel, "p-6")}>
          <h2 className="mb-1 text-base font-bold">{nombreMes(mes)} todavía no se ha conciliado</h2>
          <p className="max-w-[62ch] text-tinta-2">
            Confirma en Cargas el RCC y el extracto del mes, registra las retenciones y pulsa “Conciliar {nombreMes(mes)}”. Puedes
            volver a conciliar cuantas veces haga falta: cada ejecución guarda una foto y la bandeja se actualiza sola.
          </p>
        </section>
      )}
      {foto.isError && !sinConciliar && <p role="alert" className={avisoError}>{foto.error.message}</p>}

      {foto.data && (
        <>
          <section aria-label="Resumen del mes" className={cn(panel, "mb-4.5 p-4.5")}>
            <div className="flex flex-wrap gap-7">
              <Cifra valor={cent(suma("total"))} etiqueta="ventas a pagar en el mes" />
              <Cifra valor={cent(suma("credito"))} etiqueta="créditos recibidos" />
              <Cifra valor={cent(suma("retencion"))} etiqueta="retenciones registradas" />
              <Cifra valor={`${conteo("excepcion")}`} etiqueta="filas con excepción" alerta={conteo("excepcion") > 0} />
              <Cifra valor={`${conteo("pendiente")}`} etiqueta="filas pendientes" />
            </div>
            <p className="mt-3 text-xs text-tinta-2">
              Conciliado el {fechaHora(foto.data.ejecutada_en)} por {foto.data.ejecutada_por}. Tolerancia USD{" "}
              {String(foto.data.parametros.tolerancia_usd).replace(".", ",")}; IVA {foto.data.parametros.iva_pct} %, retención renta{" "}
              {String(foto.data.parametros.ret_renta_pct).replace(".", ",")} %, retención IVA {foto.data.parametros.ret_iva_pct} %.
            </p>
            {sinAsignar > 0 && (
              <p role="alert" className="mt-3 rounded-control border border-ajuste bg-ajuste-fondo px-3 py-2 text-sm text-ajuste">
                Hay {sinAsignar} movimiento(s) con fecha que no es día de pago (fin de semana o feriado). Revisa el extracto y las retenciones de esas fechas.
              </p>
            )}
          </section>

          <section aria-label="Detalle por día y producto" className={panel}>
            <div className="max-h-[70vh] overflow-auto">
              <table className="w-full border-separate border-spacing-0 text-sm">
                <thead className="sticky top-0 z-10">
                  <tr>
                    <th scope="col" className={th}>Pago</th>
                    <th scope="col" className={th}>Ventas del</th>
                    <th scope="col" className={th}>Producto</th>
                    <th scope="col" className={cn(th, "text-right")}>Ventas</th>
                    <th scope="col" className={cn(th, "text-right")}>Crédito</th>
                    <th scope="col" className={cn(th, "text-right")}>Retención</th>
                    <th scope="col" className={cn(th, "text-right")}>Diferencia</th>
                    <th scope="col" className={th}>Escenario</th>
                    <th scope="col" className={th}>Estado</th>
                  </tr>
                </thead>
                <tbody>
                  {dias.map((d) => {
                    const clave = d.fecha_pago + d.producto;
                    const visible = estadoVisible(d, aceptadas);
                    const exc = visible === "excepcion";
                    const ajustado = d.estado === "ok" && d.escenarios.includes("Crédito de ajuste");
                    return (
                      <Fragment key={clave}>
                        <tr className={cn("hover:bg-superficie-2", abierta === clave && "bg-superficie-2")}>
                          <td className={td}>
                            <button
                              type="button"
                              aria-expanded={abierta === clave}
                              aria-label={`Ver desglose de ${PRODUCTO[d.producto]} del ${fecha(d.fecha_pago)}`}
                              onClick={() => setAbierta(abierta === clave ? null : clave)}
                              className="font-mono tabular-nums underline underline-offset-2"
                            >
                              {fecha(d.fecha_pago).slice(0, 5)}
                            </button>
                          </td>
                          <td className={cn(td, "whitespace-nowrap")}>{rangoDias(d.dias_venta)}</td>
                          <td className={cn(td, "whitespace-nowrap")}>{PRODUCTO[d.producto]}</td>
                          <td className={cn(td, num)}>{cent(d.total)}</td>
                          <td className={cn(td, num)}>
                            {d.creditos.length === 0 ? <span className="font-sans text-tinta-2">sin crédito</span> : d.creditos.map((c) => cent(c.centavos)).join(" + ")}
                          </td>
                          <td className={cn(td, num)}>{d.retencion === 0 ? <span className="font-sans text-tinta-2">sin recibir</span> : cent(d.retencion)}</td>
                          <td className={cn(td, num, exc ? "font-bold text-exc" : visible === "ok" ? "text-ok" : "text-tinta-2")}>{cent(d.diferencia)}</td>
                          <td className={cn(td, "text-tinta-2")}>{d.motivo && d.estado !== "ok" ? d.motivo : d.escenarios.join(", ")}</td>
                          <td className={td}>
                            {visible === "aceptada" ? (
                              <Estado tipo="neutro">Aceptada</Estado>
                            ) : (
                              <Estado tipo={ajustado ? "ajuste" : ESTADO_DIA[d.estado].tipo}>{ajustado ? "Ajustado" : ESTADO_DIA[d.estado].texto}</Estado>
                            )}
                          </td>
                        </tr>
                        {abierta === clave && (
                          <tr>
                            <td colSpan={9} className="border-b border-borde bg-superficie-2">
                              <Desglose d={d} />
                            </td>
                          </tr>
                        )}
                      </Fragment>
                    );
                  })}
                </tbody>
              </table>
            </div>
          </section>
          <p className="mt-2.5 text-xs text-tinta-2">
            Pulsa la fecha de pago para ver de dónde sale cada cifra. Los pagos agrupan las ventas del último día hábil y de los fines de semana y
            feriados que lo siguen.
          </p>
        </>
      )}
    </>
  );
}
