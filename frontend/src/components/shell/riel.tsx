"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { ThemeToggle } from "@/components/theme-toggle";
import { cn } from "@/lib/utils";

// Cada fase agrega aquí su pantalla cuando existe; no se listan rutas que no existen.
const NAV = [{ href: "/", etiqueta: "Inicio" }];

function Marca() {
  return (
    <svg width="28" height="28" viewBox="0 0 28 28" aria-hidden="true">
      <rect x="1" y="1" width="26" height="26" rx="7" fill="none" stroke="currentColor" strokeWidth="2" />
      <path d="M7 11h14M7 17h14" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
      <path d="M10 16l3 3 6-8" stroke="#F2D13A" strokeWidth="2.4" fill="none" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

export function Riel() {
  const ruta = usePathname();
  return (
    <aside className="sticky top-0 flex h-screen flex-col gap-5 bg-riel p-3.5 pt-5 text-riel-tinta max-md:static max-md:h-auto max-md:flex-row max-md:flex-wrap max-md:items-center">
      <div className="flex items-center gap-2.5 px-2 text-lg font-bold" translate="no">
        <Marca />
        Cuadre
      </div>
      <nav aria-label="Principal" className="flex flex-col gap-0.5 max-md:flex-row">
        {NAV.map((n) => {
          const actual = ruta === n.href;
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
        <ThemeToggle />
      </div>
    </aside>
  );
}
