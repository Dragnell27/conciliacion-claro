"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { CalendarioMes, type EstadoDia } from "@/components/calendario-mes";
import { SelectorBancoMes, useBancoMes } from "@/components/selector-banco-mes";
import { apiGet, ApiRequestError } from "@/lib/api";
import { fecha, PRODUCTO } from "@/lib/cargas";
import { cent, estadoVisible, nombreMes, useAceptadas, type DiaConciliado, type Excepcion, type Foto } from "@/lib/conciliacion";
import { avisoError, enlaceBoton, panel, panelTitulo, titulo } from "@/lib/estilos";
import { cn } from "@/lib/utils";

const hoy = new Intl.DateTimeFormat("es-EC", { weekday: "long", day: "numeric", month: "long" }).format(new Date());

// Estado de cada día del mes para el calendario: el peor de sus productos. Los días sin pago
// (fines de semana y feriados) se muestran como agrupados en el siguiente hábil.
function estadosDelMes(foto: Foto, mes: string, aceptadas: Set<string>) {
  const [a, m] = mes.split("-").map(Number);
  const dias = new Date(Date.UTC(a, m, 0)).getUTCDate();
  const peso: Record<EstadoDia, number> = { ok: 0, ajuste: 1, proceso: 2, exc: 3 };
  // 1) Peor estado de cada día de pago entre sus productos.
  const pagos: Record<number, EstadoDia> = {};
  for (const f of foto.dias) {
    const d = Number(f.fecha_pago.slice(8, 10));
    const e: EstadoDia =
      estadoVisible(f, aceptadas) === "excepcion" ? "exc" : f.estado === "pendiente" ? "proceso" : f.escenarios.includes("Crédito de ajuste") ? "ajuste" : "ok";
    if (!(d in pagos) || peso[e] > peso[pagos[d]]) pagos[d] = e;
  }
  // 2) Los días sin pago quedan como agrupados.
  const estados: Record<number, EstadoDia> = {};
  for (let d = 1; d <= dias; d++) estados[d] = pagos[d] ?? "ajuste";
  return { estados, primerDia: (new Date(Date.UTC(a, m - 1, 1)).getUTCDay() + 6) % 7 };
}

export default function Inicio() {
  const { bancoId, mes, activos } = useBancoMes();
  const banco = activos.find((b) => b.id === bancoId);

  const foto = useQuery({
    queryKey: ["conciliacion", bancoId, mes],
    queryFn: () => apiGet<Foto>(`/conciliacion?banco_id=${encodeURIComponent(bancoId)}&mes=${mes}`),
    enabled: !!bancoId,
    retry: false,
  });
  const abiertas = useQuery({
    queryKey: ["excepciones", bancoId, "abierta"],
    queryFn: () => apiGet<{ excepciones: Excepcion[] }>(`/excepciones?banco_id=${encodeURIComponent(bancoId)}&estado=abierta`),
    enabled: !!bancoId,
  });
  const sinConciliar = foto.error instanceof ApiRequestError && foto.error.status === 404;
  const excepciones = abiertas.data?.excepciones ?? [];
  const diferenciaAbierta = excepciones.reduce((s, x) => s + Math.abs(x.diferencia), 0);
  const aceptadas = useAceptadas(bancoId);
  const alDia = (d: DiaConciliado) => ["ok", "aceptada"].includes(estadoVisible(d, aceptadas));
  const calendario = foto.data ? estadosDelMes(foto.data, mes, aceptadas) : null;
  const pagos = new Set(foto.data?.dias.map((d) => d.fecha_pago));
  const pagosCompletos = [...pagos].filter((p) => foto.data?.dias.filter((d) => d.fecha_pago === p).every(alDia)).length;

  return (
    <>
      <header className="mb-5.5 flex flex-wrap items-end justify-between gap-6">
        <div>
          <h1 className={cn(titulo, "first-letter:uppercase")}>{hoy}</h1>
          <p className="mt-1.5 max-w-[62ch] text-tinta-2">
            {excepciones.length === 0
              ? "No hay excepciones abiertas."
              : `Hay ${excepciones.length} ${excepciones.length === 1 ? "excepción abierta" : "excepciones abiertas"} por revisar.`}
          </p>
        </div>
        <SelectorBancoMes />
      </header>

      <div className="grid grid-cols-[2fr_1fr] items-start gap-4.5 max-xl:grid-cols-1">
        <section aria-labelledby="t-mes" className={panel}>
          <header className="flex flex-wrap items-center justify-between gap-3 border-b border-borde px-4.5 py-3.5">
            <h2 id="t-mes" className="text-base font-bold first-letter:uppercase">
              {banco?.nombre ?? "Banco"}, {nombreMes(mes)}
            </h2>
            {banco?.banco_pagador && <span className="text-xs text-tinta-2">Paga por {banco.banco_pagador}</span>}
          </header>
          <div className="p-4.5">
            {foto.isPending && bancoId && <p className="text-tinta-2">Cargando…</p>}
            {foto.isError && !sinConciliar && <p role="alert" className={avisoError}>{foto.error.message}</p>}
            {sinConciliar && (
              <div>
                <p className="mb-3 max-w-[56ch] text-tinta-2">
                  Este mes todavía no se ha conciliado. Carga el RCC, el extracto y las retenciones y concilia para ver el estado de cada día.
                </p>
                <Link href={`/conciliacion?banco=${bancoId}&mes=${mes}`} className={enlaceBoton}>
                  Ir a conciliación
                </Link>
              </div>
            )}
            {calendario && foto.data && (
              <div className="grid grid-cols-[auto_1fr] items-start gap-8 max-md:grid-cols-1">
                <div>
                  <CalendarioMes estados={calendario.estados} primerDia={calendario.primerDia} />
                  <div className="mt-3 flex flex-wrap gap-3.5 text-xs text-tinta-2">
                    <span><span aria-hidden="true" className="font-bold text-ok">✓ </span>Conciliado</span>
                    <span><span aria-hidden="true" className="font-bold text-ajuste">⇄ </span>Agrupado o con ajuste</span>
                    <span><span aria-hidden="true" className="font-bold text-exc">! </span>Excepción</span>
                    <span><span aria-hidden="true" className="font-bold text-proceso">◔ </span>Pendiente</span>
                  </div>
                </div>
                <div className="flex flex-col gap-4.5">
                  <div>
                    <div className="font-mono text-xl tabular-nums">
                      {pagosCompletos} de {pagos.size}
                    </div>
                    <div className="text-xs text-tinta-2">días de pago con ambos productos conciliados</div>
                  </div>
                  <div>
                    <div className={cn("font-mono text-xl tabular-nums", diferenciaAbierta > 0 && "text-exc")}>USD {cent(diferenciaAbierta)}</div>
                    <div className="text-xs text-tinta-2">diferencia sin explicar en excepciones abiertas</div>
                  </div>
                  <Link href={`/conciliacion?banco=${bancoId}&mes=${mes}`} className={cn(enlaceBoton, "w-fit")}>
                    Ver la conciliación
                  </Link>
                </div>
              </div>
            )}
          </div>
        </section>

        <section aria-labelledby="t-accion" className={panel}>
          <h2 id="t-accion" className={panelTitulo}>Requiere acción</h2>
          {abiertas.isSuccess && excepciones.length === 0 && <p className="p-4.5 text-tinta-2">Nada pendiente: todo lo conciliado cuadra.</p>}
          <ul>
            {excepciones.slice(0, 6).map((x) => (
              <li key={x.id} className="flex items-center justify-between gap-4 border-b border-borde px-4.5 py-3.5 last:border-0">
                <div>
                  <div className="font-medium">{x.motivo}</div>
                  <div className="text-xs text-tinta-2">
                    {PRODUCTO[x.producto]}, pago del {fecha(x.fecha_pago)}, diferencia USD {cent(x.diferencia)}
                  </div>
                </div>
                <Link href={`/excepciones?banco=${bancoId}&id=${x.id}`} className={enlaceBoton}>
                  Abrir<span className="sr-only"> {x.motivo} del {fecha(x.fecha_pago)}</span>
                </Link>
              </li>
            ))}
          </ul>
          {excepciones.length > 6 && (
            <p className="border-t border-borde px-4.5 py-3">
              <Link href={`/excepciones?banco=${bancoId}`} className="underline underline-offset-2">
                Ver las {excepciones.length} excepciones
              </Link>
            </p>
          )}
        </section>
      </div>
    </>
  );
}
