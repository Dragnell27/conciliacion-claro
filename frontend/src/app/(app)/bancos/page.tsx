"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { Feriados } from "@/components/bancos/feriados";
import { Estado } from "@/components/ui/estado";
import { apiGet } from "@/lib/api";
import type { Banco } from "@/lib/bancos";
import { puede, useYo } from "@/lib/sesion";

const enlace =
  "inline-flex min-h-9 items-center rounded-control border border-borde bg-superficie px-3.5 py-2 text-sm font-medium hover:border-tinta-2";

export default function Bancos() {
  const yo = useYo();
  const lista = useQuery({ queryKey: ["bancos"], queryFn: () => apiGet<{ bancos: Banco[] }>("/bancos") });
  const editar = puede(yo.data, "bancos.editar");

  return (
    <>
      <header className="mb-5.5 flex flex-wrap items-end justify-between gap-6">
        <div>
          <h1 className="text-[28px] leading-tight font-bold tracking-tight">Bancos</h1>
          <p className="mt-1.5 max-w-[62ch] text-tinta-2">
            Cada banco o cooperativa tiene sus propias reglas. Lo que dice &quot;Por confirmar&quot; espera datos de Claro.
          </p>
        </div>
        {editar && (
          <Link href="/bancos/nuevo" className={enlace}>
            Agregar banco
          </Link>
        )}
      </header>

      {lista.isPending && <p className="text-tinta-2">Cargando bancos…</p>}
      {lista.isError && (
        <p role="alert" className="text-exc">
          {lista.error.message}
        </p>
      )}
      {lista.isSuccess && (
        <section className="rounded-panel border border-borde bg-superficie" aria-label="Lista de bancos">
          <div className="overflow-auto">
            <table className="w-full border-separate border-spacing-0">
              <thead>
                <tr className="text-left text-xs text-tinta-2">
                  {["Banco", "Código en Axis", "Paga por", "Comisión", "Estado", ""].map((t, i) => (
                    <th key={i} scope="col" className="h-[34px] border-b border-borde bg-superficie-2 px-3.5 font-bold whitespace-nowrap">
                      {t || <span className="sr-only">Acciones</span>}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {lista.data.bancos.map((b) => (
                  <tr key={b.id} className="hover:bg-superficie-2">
                    <td className="h-10 border-b border-borde px-3.5 font-bold">{b.nombre}</td>
                    <td className="h-10 border-b border-borde px-3.5 font-mono">{b.codigo_axis}</td>
                    <td className="h-10 border-b border-borde px-3.5">{b.banco_pagador ?? <span className="text-tinta-2">Por confirmar</span>}</td>
                    <td className="h-10 border-b border-borde px-3.5 font-mono">
                      {b.comision_pct === null ? <span className="font-sans text-tinta-2">Por confirmar</span> : `${String(b.comision_pct).replace(".", ",")} %`}
                    </td>
                    <td className="h-10 border-b border-borde px-3.5">
                      <Estado tipo={b.activo ? "ok" : "proceso"}>{b.activo ? "Activo" : "Inactivo"}</Estado>
                    </td>
                    <td className="h-10 border-b border-borde px-3.5 text-right">
                      <Link href={`/bancos/${b.id}`} className={enlace}>
                        {editar ? "Editar" : "Ver"}
                        <span className="sr-only"> {b.nombre}</span>
                      </Link>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      )}
      <Feriados editable={puede(yo.data, "feriados.editar")} />
    </>
  );
}
