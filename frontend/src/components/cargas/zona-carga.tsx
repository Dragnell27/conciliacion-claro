"use client";

import { useRef, useState, type DragEvent } from "react";
import { cn } from "@/lib/utils";

type Props = {
  id: string;
  titulo: string;
  ayuda: string;
  deshabilitada: boolean;
  subiendo: boolean;
  error?: string;
  onArchivo: (f: File) => void;
};

// Zona para soltar o elegir un archivo. El servidor valida el formato real; la extensión aquí solo orienta.
export function ZonaCarga({ id, titulo, ayuda, deshabilitada, subiendo, error, onArchivo }: Props) {
  const input = useRef<HTMLInputElement>(null);
  const [encima, setEncima] = useState(false);

  function soltar(e: DragEvent) {
    e.preventDefault();
    setEncima(false);
    const f = e.dataTransfer.files[0];
    if (f && !deshabilitada) onArchivo(f);
  }

  return (
    <section aria-labelledby={`${id}-t`} className="flex flex-col gap-2.5 rounded-panel border border-borde bg-superficie p-4.5">
      <h2 id={`${id}-t`} className="text-base font-bold">
        {titulo}
      </h2>
      <div
        onDragOver={(e) => {
          e.preventDefault();
          if (!deshabilitada) setEncima(true);
        }}
        onDragLeave={() => setEncima(false)}
        onDrop={soltar}
        className={cn(
          "rounded-panel border-[1.5px] border-dashed border-tinta-2 bg-superficie-2 p-5 text-center",
          encima && "border-solid border-primario",
          error && "border-solid border-exc bg-exc-fondo",
        )}
      >
        {subiendo ? (
          <p role="status" className="font-bold">
            Leyendo y validando el archivo…
          </p>
        ) : error ? (
          <p role="alert" className="font-medium text-exc">
            {error}
          </p>
        ) : (
          <>
            <p className="font-bold">Arrastra el archivo aquí</p>
            <p className="mt-1 text-xs text-tinta-2">{ayuda}</p>
          </>
        )}
      </div>
      <input
        ref={input}
        id={id}
        type="file"
        accept=".xlsx,.xls,.csv,.txt"
        className="sr-only"
        disabled={deshabilitada || subiendo}
        onChange={(e) => {
          const f = e.target.files?.[0];
          if (f) onArchivo(f);
          e.target.value = "";
        }}
      />
      <label
        htmlFor={id}
        aria-disabled={deshabilitada || subiendo}
        className={cn(
          "inline-flex min-h-9 w-fit cursor-pointer items-center rounded-control border border-borde bg-superficie px-3.5 py-2 text-sm font-medium hover:border-tinta-2",
          (deshabilitada || subiendo) && "cursor-not-allowed opacity-50",
        )}
      >
        Elegir archivo
      </label>
      <p className="text-xs text-tinta-2">Formatos: .xlsx, .xls exportado como tabla, .csv o .txt. Máximo 25&nbsp;MB.</p>
    </section>
  );
}
