"use client";

import { useSyncExternalStore } from "react";

type Tema = "claro" | "oscuro";

// El tema vive en una cookie que el servidor lee al renderizar el <html>: no hace
// falta un script en línea y así queda compatible con una CSP estricta.
const suscribir = (cb: () => void) => {
  const obs = new MutationObserver(cb);
  obs.observe(document.documentElement, { attributes: true, attributeFilter: ["data-tema"] });
  return () => obs.disconnect();
};
const leer = (): Tema => (document.documentElement.dataset.tema === "oscuro" ? "oscuro" : "claro");

export function ThemeToggle() {
  const tema = useSyncExternalStore(suscribir, leer, () => "claro" as Tema);

  function cambiar() {
    const nuevo: Tema = tema === "oscuro" ? "claro" : "oscuro";
    document.documentElement.dataset.tema = nuevo;
    document.cookie = `tema=${nuevo}; path=/; max-age=31536000; samesite=lax`;
  }

  return (
    <button
      type="button"
      onClick={cambiar}
      className="rounded-control border border-white/25 px-2.5 py-1.5 text-center text-riel-tinta hover:bg-white/10"
    >
      {tema === "oscuro" ? "Cambiar a tema claro" : "Cambiar a tema oscuro"}
    </button>
  );
}
