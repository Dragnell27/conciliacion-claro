"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { ThemeToggle } from "@/components/theme-toggle";
import { apiPost } from "@/lib/api";
import { puede, ROL_ETIQUETA, type Permiso, type Yo } from "@/lib/sesion";
import { cn } from "@/lib/utils";

// Cada fase agrega aquí su pantalla cuando existe; no se listan rutas que no existen.
const NAV: { href: string; etiqueta: string; permiso?: Permiso }[] = [
  { href: "/", etiqueta: "Inicio" },
  { href: "/cargas", etiqueta: "Cargas", permiso: "cargas.ver" },
  { href: "/retenciones", etiqueta: "Retenciones", permiso: "conciliacion.ver" },
  { href: "/conciliacion", etiqueta: "Conciliación", permiso: "conciliacion.ver" },
  { href: "/excepciones", etiqueta: "Excepciones", permiso: "conciliacion.ver" },
  { href: "/cierre", etiqueta: "Cierre del mes", permiso: "conciliacion.ver" },
  { href: "/bancos", etiqueta: "Bancos", permiso: "bancos.ver" },
];

function Marca() {
  return (
    <svg width="28" height="28" viewBox="0 0 28 28" aria-hidden="true">
      <rect x="1" y="1" width="26" height="26" rx="7" fill="none" stroke="currentColor" strokeWidth="2" />
      <path d="M7 11h14M7 17h14" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
      <path d="M10 16l3 3 6-8" stroke="#F2D13A" strokeWidth="2.4" fill="none" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

export function Riel({ yo }: { yo: Yo }) {
  const ruta = usePathname();
  const router = useRouter();
  const cliente = useQueryClient();
  const salir = useMutation({
    mutationFn: () => apiPost("/auth/logout"),
    // Si la sesión ya había terminado el servidor responde 401: igual se sale.
    onSettled: () => {
      cliente.clear();
      router.replace("/login");
    },
  });

  return (
    <aside className="sticky top-0 flex h-screen flex-col gap-5 bg-riel p-3.5 pt-5 text-riel-tinta max-md:static max-md:h-auto max-md:flex-row max-md:flex-wrap max-md:items-center">
      <div className="flex items-center gap-2.5 px-2 text-lg font-bold" translate="no">
        <Marca />
        Cuadre
      </div>
      <nav aria-label="Principal" className="flex flex-col gap-0.5 max-md:flex-row">
        {NAV.filter((n) => !n.permiso || puede(yo, n.permiso)).map((n) => {
          const actual = n.href === "/" ? ruta === "/" : ruta.startsWith(n.href);
          return (
            <Link
              key={n.href}
              href={n.href}
              aria-current={actual ? "page" : undefined}
              className={cn(
                "rounded-control px-2.5 py-2 hover:bg-white/10",
                actual && "bg-marcador font-bold text-sobre-marcador hover:bg-marcador",
              )}
            >
              {n.etiqueta}
            </Link>
          );
        })}
      </nav>
      <div className="mt-auto flex flex-col gap-2.5 text-[13px] text-riel-tenue max-md:mt-0 max-md:ml-auto max-md:flex-row max-md:items-center">
        <div>
          <strong className="block font-medium text-riel-tinta">{yo.nombre}</strong>
          {ROL_ETIQUETA[yo.rol]}
        </div>
        <ThemeToggle />
        <button type="button" onClick={() => salir.mutate()} disabled={salir.isPending} className="text-left underline">
          Cerrar sesión
        </button>
      </div>
    </aside>
  );
}
