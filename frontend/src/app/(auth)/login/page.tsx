"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";
import { CalendarioMes, type EstadoDia } from "@/components/calendario-mes";
import { Button } from "@/components/ui/button";
import { apiPost } from "@/lib/api";
import type { Yo } from "@/lib/sesion";

// Noviembre de 2026: el 1 cae domingo. Es decoración; no son datos reales.
const MES_DECORATIVO: Record<number, EstadoDia> = Object.fromEntries(
  Array.from({ length: 29 }, (_, i) => [i + 1, [1, 2, 3, 6, 7, 8, 13, 14, 15, 20, 21, 22, 23, 27, 28, 29].includes(i + 1) ? "ajuste" : [24, 25].includes(i + 1) ? "exc" : "ok"]),
);

export default function Login() {
  const router = useRouter();
  const cliente = useQueryClient();
  const [usuario, setUsuario] = useState("");
  const [clave, setClave] = useState("");

  const entrar = useMutation({
    mutationFn: () => apiPost<Yo>("/auth/login", { usuario, clave }),
    onSuccess: (yo) => {
      cliente.setQueryData(["yo"], yo);
      router.replace("/");
    },
  });

  function enviar(e: FormEvent) {
    e.preventDefault();
    entrar.mutate();
  }

  return (
    <div className="grid min-h-screen grid-cols-[1.1fr_1fr] max-md:grid-cols-1">
      <div className="flex flex-col justify-between bg-riel p-12 text-riel-tinta max-md:hidden">
        <div className="text-lg font-bold" translate="no">
          Cuadre
        </div>
        {/* Los tokens del tema oscuro dan a las celdas colores legibles sobre el fondo del riel. */}
        <div data-tema="oscuro">
          <CalendarioMes estados={MES_DECORATIVO} primerDia={6} />
          <p className="mt-5 max-w-[26ch] text-xl text-riel-tinta">Cada día del mes, a cero.</p>
        </div>
        <p className="text-xs text-riel-tenue">
          Conciliación, compensación y liquidación con trazabilidad hasta el archivo de origen.
        </p>
      </div>
      <div className="flex items-center justify-center p-12 max-md:p-6">
        <form onSubmit={enviar} className="w-full max-w-[380px]" noValidate>
          <h1 className="mb-1.5 text-[28px] leading-tight font-bold tracking-tight">Ingresar</h1>
          <p className="mb-5.5 text-tinta-2">Usa tu usuario de Tesorería.</p>

          {entrar.isError && (
            <div role="alert" className="mb-3.5 rounded-control border border-exc bg-exc-fondo px-3 py-2.5 font-medium text-exc">
              {entrar.error.message}
            </div>
          )}

          <div className="mb-3.5">
            <label htmlFor="usuario" className="mb-1 block font-medium">
              Usuario
            </label>
            <input
              id="usuario"
              name="username"
              autoComplete="username"
              spellCheck={false}
              required
              value={usuario}
              onChange={(e) => setUsuario(e.target.value)}
              className="min-h-9 w-full rounded-control border border-borde bg-superficie px-2.5 py-2 hover:border-tinta-2"
            />
          </div>
          <div className="mb-3.5">
            <label htmlFor="clave" className="mb-1 block font-medium">
              Contraseña
            </label>
            <input
              id="clave"
              name="password"
              type="password"
              autoComplete="current-password"
              required
              value={clave}
              onChange={(e) => setClave(e.target.value)}
              className="min-h-9 w-full rounded-control border border-borde bg-superficie px-2.5 py-2 hover:border-tinta-2"
            />
          </div>
          <Button type="submit" variant="primario" className="w-full" disabled={entrar.isPending || !usuario || !clave}>
            {entrar.isPending ? "Ingresando…" : "Ingresar"}
          </Button>
          <p className="mt-3.5 text-xs text-tinta-2">Tras 5 intentos fallidos la cuenta se bloquea 15 minutos.</p>
        </form>
      </div>
    </div>
  );
}
