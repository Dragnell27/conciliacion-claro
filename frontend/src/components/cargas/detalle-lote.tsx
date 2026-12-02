"use client";

import { Button } from "@/components/ui/button";
import { Estado } from "@/components/ui/estado";
import { COLUMNAS_MUESTRA, entero, fecha, FUENTES, monto, montoCentavos, PRODUCTO, type Detalle } from "@/lib/cargas";
import { cn } from "@/lib/utils";

const ESTADO = {
  borrador: { tipo: "proceso", texto: "En revisión" },
  confirmado: { tipo: "ok", texto: "Confirmado" },
  descartado: { tipo: "neutro", texto: "Descartado" },
} as const;

type Props = {
  lote: Detalle;
  puedeCargar: boolean;
  ocupado: boolean;
  onConfirmar: () => void;
  onDescartar: () => void;
};

function Cifra({ valor, etiqueta, alerta }: { valor: string; etiqueta: string; alerta?: boolean }) {
  return (
    <div className="flex flex-col gap-0.5">
      <span className={cn("font-mono text-xl tabular-nums", alerta && "text-exc")}>{valor}</span>
      <span className="text-xs text-tinta-2">{etiqueta}</span>
    </div>
  );
}

const celda = "h-9 border-b border-borde px-3.5 whitespace-nowrap";
const encabezado = "h-[34px] border-b border-borde bg-superficie-2 px-3.5 text-left text-xs font-bold whitespace-nowrap text-tinta-2";

// "Qué se cargó": lo que se leyó, lo que se omitió y por qué, los errores fila por fila y una muestra.
export function DetalleLote({ lote, puedeCargar, ocupado, onConfirmar, onDescartar }: Props) {
  const estado = ESTADO[lote.estado];
  const conErrores = lote.filas_error > 0;
  const omitidas = Object.entries(lote.omitidas).filter(([, n]) => n > 0);

  return (
    <section aria-labelledby="t-lote" className="rounded-panel border border-borde bg-superficie">
      <header className="flex flex-wrap items-center justify-between gap-3 border-b border-borde px-4.5 py-3.5">
        <div>
          <h2 id="t-lote" className="text-base font-bold">
            Qué se cargó: {lote.nombre_archivo}
          </h2>
          <p className="text-xs text-tinta-2">
            {FUENTES[lote.fuente].titulo}. Lote {lote.id.slice(0, 8)}, por {lote.cargado_por}.
          </p>
        </div>
        {conErrores ? (
          <Estado tipo="exc">
            {entero(lote.filas_error)} {lote.filas_error === 1 ? "fila con error" : "filas con error"}
          </Estado>
        ) : (
          <Estado tipo={estado.tipo}>{lote.estado === "borrador" ? "Leído sin errores" : estado.texto}</Estado>
        )}
      </header>

      <div className="p-4.5">
        <div className="mb-4.5 flex flex-wrap gap-7">
          <Cifra valor={entero(lote.filas_leidas)} etiqueta="filas leídas" />
          <Cifra valor={entero(lote.filas_error)} etiqueta="filas con error" alerta={conErrores} />
          {lote.fecha_desde && <Cifra valor={`${fecha(lote.fecha_desde)} a ${fecha(lote.fecha_hasta)}`} etiqueta="rango de fechas" />}
          {Object.entries(lote.totales_centavos).map(([k, c]) => (
            <Cifra key={k} valor={montoCentavos(c)} etiqueta={`total ${PRODUCTO[k]?.toLowerCase() ?? k}`} />
          ))}
        </div>

        {omitidas.length > 0 && (
          <p className="mb-3 text-sm text-tinta-2">
            No se tomaron:{" "}
            {omitidas.map(([motivo, n], i) => (
              <span key={motivo}>
                {i > 0 && ", "}
                {entero(n)} {n === 1 ? "fila" : "filas"} de {motivo}
              </span>
            ))}
            .
          </p>
        )}

        {lote.superpuestos.length > 0 && !conErrores && lote.estado === "borrador" && (
          <div role="alert" className="mb-4 rounded-control border border-ajuste bg-ajuste-fondo px-3 py-2.5 text-sm text-ajuste">
            <strong>Fechas ya cargadas.</strong> Este archivo cubre días de{" "}
            {lote.superpuestos.map((s) => `${s.nombre_archivo} (${fecha(s.fecha_desde)} a ${fecha(s.fecha_hasta)})`).join(", ")}. Si lo
            confirmas, esos días tendrán dos fuentes; descarta el que sobre.
          </div>
        )}

        {conErrores && (
          <>
            <h3 className="mb-2 font-bold">Errores por fila</h3>
            <p className="mb-3 text-sm text-tinta-2">
              Corrige el archivo y súbelo otra vez. Un lote con errores no se puede confirmar
              {lote.errores.length < lote.filas_error && `; se muestran los primeros ${entero(lote.errores.length)}`}.
            </p>
            <div className="mb-4 max-h-80 overflow-auto rounded-control border border-borde">
              <table className="w-full border-separate border-spacing-0 text-sm">
                <thead className="sticky top-0">
                  <tr>
                    <th scope="col" className={`${encabezado} text-right`}>Fila</th>
                    <th scope="col" className={encabezado}>Columna</th>
                    <th scope="col" className={encabezado}>Qué pasa</th>
                  </tr>
                </thead>
                <tbody>
                  {lote.errores.map((e, i) => (
                    <tr key={i}>
                      <td className={`${celda} text-right font-mono tabular-nums`}>{e.fila}</td>
                      <td className={celda}>{e.columna}</td>
                      <td className={`${celda} text-exc`}>{e.mensaje}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </>
        )}

        {lote.muestra.length > 0 && (
          <>
            <h3 className="mb-2 font-bold">Primeras filas, ya normalizadas</h3>
            <div className="mb-4 overflow-auto rounded-control border border-borde">
              <table className="w-full border-separate border-spacing-0 text-sm">
                <thead>
                  <tr>
                    {COLUMNAS_MUESTRA[lote.fuente].map((c) => (
                      <th key={c.clave} scope="col" className={cn(encabezado, c.num && "text-right")}>
                        {c.titulo}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {lote.muestra.map((f, i) => (
                    <tr key={i} className="hover:bg-superficie-2">
                      {COLUMNAS_MUESTRA[lote.fuente].map((c) => {
                        const v = f[c.clave];
                        let texto = v === null || v === undefined ? "" : String(v);
                        if (c.fecha) texto = fecha(texto);
                        if (c.clave === "valor" || c.clave === "importe") texto = monto(texto);
                        if (c.clave === "producto") texto = PRODUCTO[texto] ?? texto;
                        return (
                          <td key={c.clave} className={cn(celda, c.num && "text-right font-mono tabular-nums", (c.clave === "info_adicional" || c.clave === "texto") && "max-w-80 truncate")}>
                            {texto}
                          </td>
                        );
                      })}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </>
        )}

        {puedeCargar && lote.estado === "borrador" && (
          <div className="flex flex-wrap gap-2">
            {!conErrores && (
              <Button variant="primario" disabled={ocupado} onClick={onConfirmar}>
                Confirmar lote
              </Button>
            )}
            <Button disabled={ocupado} onClick={onDescartar}>
              Descartar lote
            </Button>
          </div>
        )}
        <p className="mt-3 text-xs text-tinta-2">
          Los teléfonos se guardan enmascarados. El archivo original se conserva con su huella digital para auditoría.
        </p>
      </div>
    </section>
  );
}
