"use client";

import { useQuery } from "@tanstack/react-query";
import { Button } from "@/components/ui/button";
import { Estado } from "@/components/ui/estado";
import { apiGet } from "@/lib/api";

type Health = { status: string; db: string };

export default function Inicio() {
  const salud = useQuery({ queryKey: ["health"], queryFn: () => apiGet<Health>("/health") });

  return (
    <>
      <header className="mb-5.5">
        <h1 className="text-[28px] leading-tight font-bold tracking-tight">Inicio</h1>
        <p className="mt-1.5 max-w-[62ch] text-tinta-2">
          Aquí aparecerá el calendario del mes por banco y lo que requiere acción hoy.
        </p>
      </header>

      <section aria-labelledby="t-sistema" className="max-w-xl rounded-panel border border-borde bg-superficie">
        <header className="flex items-center justify-between gap-3 border-b border-borde px-4.5 py-3.5">
          <h2 id="t-sistema" className="text-base font-bold">
            Estado del sistema
          </h2>
          {salud.isPending && <Estado tipo="proceso">Comprobando</Estado>}
          {salud.isSuccess && <Estado tipo="ok">Conectado</Estado>}
          {salud.isError && <Estado tipo="exc">Sin conexión</Estado>}
        </header>
        <div className="flex items-center justify-between gap-4 p-4.5" aria-live="polite">
          {salud.isSuccess && <p className="text-tinta-2">El servicio y la base de datos responden.</p>}
          {salud.isPending && <p className="text-tinta-2">Comprobando el servicio…</p>}
          {salud.isError && (
            <>
              <p className="text-exc">{salud.error.message}</p>
              <Button onClick={() => salud.refetch()}>Reintentar</Button>
            </>
          )}
        </div>
      </section>
    </>
  );
}
