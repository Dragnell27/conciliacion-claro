"use client";

import { useRouter } from "next/navigation";
import { useEffect, type ReactNode } from "react";
import { Riel } from "@/components/shell/riel";
import { ApiRequestError } from "@/lib/api";
import { useYo } from "@/lib/sesion";

// Todo lo que está dentro de (app) exige sesión válida; si el servidor responde 401 se va al login.
export default function LayoutApp({ children }: { children: ReactNode }) {
  const router = useRouter();
  const yo = useYo();
  const sinSesion = yo.error instanceof ApiRequestError && yo.error.status === 401;

  useEffect(() => {
    if (sinSesion) router.replace("/login");
  }, [sinSesion, router]);

  if (yo.isPending || sinSesion) {
    return (
      <div className="grid min-h-screen place-items-center text-tinta-2" role="status">
        Cargando…
      </div>
    );
  }
  if (yo.isError) {
    return (
      <div className="grid min-h-screen place-items-center p-6 text-center" role="alert">
        <p className="max-w-md text-exc">{yo.error.message}</p>
      </div>
    );
  }

  return (
    <>
      <a
        href="#contenido"
        className="absolute -top-12 left-2 z-10 rounded-control bg-marcador px-3.5 py-2 font-bold text-sobre-marcador focus:top-2"
      >
        Saltar al contenido
      </a>
      <div className="grid min-h-screen grid-cols-[232px_1fr] max-md:grid-cols-1">
        <Riel yo={yo.data} />
        <main id="contenido" className="min-w-0 px-9 pt-7 pb-14 max-md:px-4">
          {children}
        </main>
      </div>
    </>
  );
}
