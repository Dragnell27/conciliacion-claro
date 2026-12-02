"use client";

import { useQuery } from "@tanstack/react-query";
import { useRouter, useSearchParams } from "next/navigation";
import { apiGet } from "@/lib/api";
import type { Banco } from "@/lib/bancos";
import { mesActual } from "@/lib/conciliacion";

/** Banco y mes viven en la URL (?banco=...&mes=2026-11): se pueden enlazar y sobreviven a recargar. */
export function useBancoMes() {
  const params = useSearchParams();
  const bancos = useQuery({
    queryKey: ["bancos"],
    queryFn: () => apiGet<{ bancos: Banco[] }>("/bancos"),
  });
  const activos = bancos.data?.bancos.filter((b) => b.activo) ?? [];
  const bancoId = params.get("banco") || activos[0]?.id || "";
  const mes = /^\d{4}-\d{2}$/.test(params.get("mes") ?? "")
    ? params.get("mes")!
    : mesAnterior();
  return { bancos, activos, bancoId, mes };
}

// Por defecto se concilia el mes anterior: el mes en curso todavía no tiene todos sus pagos.
function mesAnterior() {
  const [a, m] = mesActual().split("-").map(Number);
  const d = new Date(Date.UTC(a, m - 2, 1));
  return d.toISOString().slice(0, 7);
}

/** sinMes: para pantallas que trabajan por banco y no por mes, como Cargas. */
export function SelectorBancoMes({ sinMes }: { sinMes?: boolean }) {
  const router = useRouter();
  const params = useSearchParams();
  const { activos, bancoId, mes } = useBancoMes();

  function cambiar(clave: string, valor: string) {
    const p = new URLSearchParams(params);
    p.set(clave, valor);
    router.replace(`?${p.toString()}`);
  }

  return (
    <div className="flex flex-wrap items-end gap-3">
      <div>
        <label
          htmlFor="banco"
          className="mb-1 block text-xs font-medium text-tinta-2"
        >
          Banco
        </label>
        <select
          id="banco"
          value={bancoId}
          onChange={(e) => cambiar("banco", e.target.value)}
          className="min-h-9 rounded-control border border-borde bg-superficie px-2.5 py-2"
        >
          {activos.map((b) => (
            <option key={b.id} value={b.id}>
              {b.nombre}
            </option>
          ))}
        </select>
      </div>
      {!sinMes && (
        <div>
          <label
            htmlFor="mes"
            className="mb-1 block text-xs font-medium text-tinta-2"
          >
            Mes de pagos
          </label>
          <input
            id="mes"
            type="month"
            value={mes}
            onChange={(e) => e.target.value && cambiar("mes", e.target.value)}
            className="min-h-9 rounded-control border border-borde bg-superficie px-2.5 py-1.5"
          />
        </div>
      )}
    </div>
  );
}
