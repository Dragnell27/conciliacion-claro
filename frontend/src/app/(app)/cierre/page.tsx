"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";
import { SelectorBancoMes, useBancoMes } from "@/components/selector-banco-mes";
import { Button } from "@/components/ui/button";
import { Estado } from "@/components/ui/estado";
import { apiGet, apiPost, ApiRequestError } from "@/lib/api";
import { fecha, fechaHora, PRODUCTO } from "@/lib/cargas";
import { DESCRIPCION, vigente, type Documento, type Etapa, type EtapaEstado, type Resumen } from "@/lib/cierre";
import { cent, nombreMes } from "@/lib/conciliacion";
import { avisoError, entrada, panel, titulo } from "@/lib/estilos";
import { puede, ROL_ETIQUETA, useYo, type Yo } from "@/lib/sesion";
import { cn } from "@/lib/utils";

const ESTADO_DOC = {
  en_revision: <Estado tipo="proceso">En revisión</Estado>,
  aprobado: <Estado tipo="ok">Aprobado</Estado>,
  anulado: <Estado tipo="neutro">Anulado</Estado>,
};

const num = (v: unknown) => (typeof v === "number" ? v : 0);

function Cifra({ k, v }: { k: string; v: string }) {
  return (
    <div className="flex flex-col gap-0.5">
      <span className="font-mono tabular-nums">{v}</span>
      <span className="text-xs text-tinta-2">{k}</span>
    </div>
  );
}

/** Resumen de lo que contiene el documento, según la etapa. */
function Contenido({ d }: { d: Documento }) {
  const c = d.contenido;
  const cifras: [string, string][] =
    d.etapa === "conciliacion"
      ? [["ventas", cent(num(c.ventas))], ["créditos", cent(num(c.creditos))], ["retenciones", cent(num(c.retenciones))], ["diferencias aceptadas", cent(num(c.diferencias_aceptadas))]]
      : d.etapa === "iou"
        ? [["CxC a dar de baja", cent(num(c.total_cxc))], ["créditos", cent(num(c.total_creditos))], ["retenciones", cent(num(c.total_retenciones))], ["ajustes", cent(num(c.total_ajustes))]]
        : d.etapa === "liquidacion"
          ? [["ventas netas", cent(num(c.subtotal))], [`comisión ${c.comision_pct} %`, cent(num(c.comision))], [`IVA ${c.iva_pct} %`, cent(num(c.iva))], ["total a facturar", cent(num(c.total))]]
          : [["factura", String(c.factura_numero)], ["total", cent(num(c.total))], ["provisión", `${c.codigo_provision} por ${cent(num(c.monto_provision))}`], ["anexo", String(c.numero_anexo)]];
  return (
    <div className="flex flex-wrap gap-x-7 gap-y-3">
      {cifras.map(([k, v]) => (
        <Cifra key={k} k={k} v={v} />
      ))}
    </div>
  );
}

/** Firmas: quién aprobó y qué rol falta. */
function Firmas({ etapa, d }: { etapa: EtapaEstado; d?: Documento }) {
  return (
    <div className="flex flex-wrap gap-2">
      {d && (
        <span className="rounded-full border border-borde px-2.5 py-0.5 text-xs text-tinta-2">
          Preparó {d.preparado_por}, {fechaHora(d.preparado_en)}
        </span>
      )}
      {etapa.requeridos.map((r) => {
        const a = d?.aprobaciones.find((x) => x.rol === r);
        return (
          <span key={r} className={cn("rounded-full border px-2.5 py-0.5 text-xs", a ? "border-ok font-bold text-ok" : "border-borde text-tinta-2")}>
            {a ? `✓ ${ROL_ETIQUETA[r]}: ${a.usuario}` : `${ROL_ETIQUETA[r]}: pendiente`}
          </span>
        );
      })}
    </div>
  );
}

type Acciones = {
  yo: Yo;
  ocupado: boolean;
  preparar: (etapa: Etapa, extra?: Record<string, string>) => void;
  aprobar: (id: string) => void;
  anular: (id: string) => void;
};

/** Un documento (o el espacio para prepararlo) con sus acciones. */
function Bloque({ etapa, producto, bloqueo, a, extra, antesDePreparar }: {
  etapa: EtapaEstado;
  producto: string | null;
  /** Por qué todavía no se puede preparar; vacío si se puede. */
  bloqueo: string;
  a: Acciones;
  extra?: Record<string, string>;
  antesDePreparar?: ReactNode;
}) {
  const d = vigente(etapa, producto);
  const anulados = etapa.documentos.filter((x) => x.estado === "anulado" && x.producto === producto);
  const puedoAprobar = d?.estado === "en_revision" && d.faltan.includes(a.yo.rol) && d.preparado_por_id !== a.yo.id && puede(a.yo, "cierre.aprobar");

  return (
    <div className="flex flex-col gap-3">
      {producto && <h3 className="font-bold">{PRODUCTO[producto]}</h3>}
      {d ? (
        <>
          <div className="flex flex-wrap items-center gap-3">
            {ESTADO_DOC[d.estado]}
            <span className="font-mono text-xs text-tinta-2" title="Huella SHA-256 del contenido aprobado">
              huella {d.sha256.slice(0, 12)}
            </span>
          </div>
          <Contenido d={d} />
          <Firmas etapa={etapa} d={d} />
          <div className="flex flex-wrap gap-2">
            {puedoAprobar && (
              <Button variant="primario" disabled={a.ocupado} onClick={() => a.aprobar(d.id)}>
                Aprobar como {ROL_ETIQUETA[a.yo.rol]}
              </Button>
            )}
            {d.formato && (
              <a href={`/api/v1/cierre/documentos/${d.id}/archivo`} className="inline-flex min-h-9 items-center rounded-control border border-borde bg-superficie px-3.5 py-2 text-sm font-medium hover:border-tinta-2">
                Descargar {d.formato === "pdf" ? "PDF" : "Excel"}
              </a>
            )}
            {puede(a.yo, "cierre.anular") && (
              <Button disabled={a.ocupado} onClick={() => a.anular(d.id)}>
                Anular
              </Button>
            )}
          </div>
          {d.estado === "en_revision" && d.preparado_por_id === a.yo.id && d.faltan.length > 0 && (
            <p className="text-xs text-tinta-2">Lo preparaste tú: lo aprueba otra persona.</p>
          )}
        </>
      ) : (
        <>
          <Firmas etapa={etapa} />
          {antesDePreparar}
          {puede(a.yo, "cierre.preparar") ? (
            <div>
              <Button
                variant="primario"
                disabled={a.ocupado || !!bloqueo}
                onClick={() => a.preparar(etapa.etapa, { ...(producto ? { producto } : {}), ...extra })}
              >
                Preparar{producto ? ` ${PRODUCTO[producto]}` : ""}
              </Button>
              {bloqueo && <p className="mt-1.5 text-xs text-tinta-2">{bloqueo}</p>}
            </div>
          ) : (
            <p className="text-sm text-tinta-2">Todavía no se ha preparado.</p>
          )}
        </>
      )}
      {anulados.length > 0 && (
        <details className="text-xs text-tinta-2">
          <summary className="cursor-pointer">{anulados.length} versión(es) anulada(s)</summary>
          <ul className="mt-1.5 flex flex-col gap-1">
            {anulados.map((x) => (
              <li key={x.id}>
                Preparada por {x.preparado_por} el {fechaHora(x.preparado_en)}; anulada por {x.anulado_por ?? "el sistema"}
                {x.anulado_en && ` el ${fechaHora(x.anulado_en)}`}, con el motivo: {x.motivo_anulacion}
              </li>
            ))}
          </ul>
        </details>
      )}
    </div>
  );
}

function Factura({ resumen, bancoId, mes, puedePreparar, alGuardar }: { resumen: Resumen; bancoId: string; mes: string; puedePreparar: boolean; alGuardar: () => void }) {
  const f = resumen.factura;
  const [v, setV] = useState({ numero: "", fecha: "", subtotal: "", iva: "", total: "" });
  const [errores, setErrores] = useState<Record<string, string>>({});
  const guardar = useMutation({
    mutationFn: () => apiPost("/cierre/factura", { banco_id: bancoId, mes, ...v }),
    onSuccess: () => {
      setErrores({});
      alGuardar();
    },
    onError: (e) => setErrores(e instanceof ApiRequestError ? e.campos : {}),
  });
  return (
    <div className="rounded-control border border-borde bg-superficie-2 p-3.5">
      <h3 className="mb-2 font-bold">Factura del banco</h3>
      {f && (
        <div className="mb-3">
          <p className="text-sm">
            Nº <span className="font-mono">{f.numero}</span> del {fecha(f.fecha)}: subtotal {cent(f.subtotal)}, IVA {cent(f.iva)}, total {cent(f.total)}.
          </p>
          {resumen.validacion.valida ? (
            <p className="mt-1 text-sm font-bold text-ok">✓ Coincide con la liquidación aprobada.</p>
          ) : (
            <ul className="mt-1 text-sm text-exc">
              {resumen.validacion.diferencias.map((x) => (
                <li key={x}>! {x}</li>
              ))}
            </ul>
          )}
        </div>
      )}
      {puedePreparar && (
        <form
          noValidate
          onSubmit={(e) => {
            e.preventDefault();
            guardar.mutate();
          }}
          className="grid grid-cols-5 items-end gap-2 max-lg:grid-cols-2"
        >
          {(
            [
              ["numero", "Número", "text"],
              ["fecha", "Fecha", "date"],
              ["subtotal", "Subtotal", "text"],
              ["iva", "IVA", "text"],
              ["total", "Total", "text"],
            ] as const
          ).map(([k, etiqueta, tipo]) => (
            <div key={k}>
              <label htmlFor={`factura-${k}`} className="mb-1 block text-xs font-medium">
                {etiqueta}
              </label>
              <input
                id={`factura-${k}`}
                name={k}
                type={tipo}
                autoComplete="off"
                inputMode={tipo === "text" && k !== "numero" ? "decimal" : undefined}
                value={v[k]}
                onChange={(e) => setV({ ...v, [k]: e.target.value })}
                className={cn(entrada, "font-mono")}
              />
              {errores[k] && <p className="mt-1 text-xs text-exc">{errores[k]}</p>}
            </div>
          ))}
          <Button type="submit" disabled={guardar.isPending} className="col-span-full w-fit">
            {f ? "Reemplazar factura" : "Registrar factura"}
          </Button>
          {guardar.isError && !Object.keys(errores).length && <p role="alert" className={cn(avisoError, "col-span-full")}>{guardar.error.message}</p>}
        </form>
      )}
    </div>
  );
}

export default function Cierre() {
  const cliente = useQueryClient();
  const yo = useYo();
  const { bancoId, mes } = useBancoMes();
  const [aviso, setAviso] = useState("");
  const [provision, setProvision] = useState({ codigo: "", monto: "" });

  const resumen = useQuery({
    queryKey: ["cierre", bancoId, mes],
    queryFn: () => apiGet<Resumen>(`/cierre?banco_id=${encodeURIComponent(bancoId)}&mes=${mes}`),
    enabled: !!bancoId,
  });
  const refrescar = () => {
    cliente.invalidateQueries({ queryKey: ["cierre", bancoId, mes] });
    cliente.invalidateQueries({ queryKey: ["conciliacion", bancoId, mes] });
  };
  const accion = useMutation({
    mutationFn: ({ ruta, cuerpo }: { ruta: string; cuerpo: Record<string, unknown>; aviso: string }) => apiPost(ruta, cuerpo),
    onMutate: () => setAviso(""),
    onSuccess: (_, x) => {
      setAviso(x.aviso);
      refrescar();
    },
  });

  if (!yo.data) return null;
  const a: Acciones = {
    yo: yo.data,
    ocupado: accion.isPending,
    preparar: (etapa, extra) =>
      accion.mutate({ ruta: "/cierre/preparar", cuerpo: { banco_id: bancoId, mes, etapa, ...extra }, aviso: "Documento preparado: queda en revisión." }),
    aprobar: (id) => accion.mutate({ ruta: `/cierre/documentos/${id}/aprobar`, cuerpo: {}, aviso: "Aprobación registrada." }),
    anular: (id) => {
      const motivo = window.prompt("¿Por qué se anula? Las etapas que dependen de esta también se anulan.");
      if (motivo?.trim()) accion.mutate({ ruta: `/cierre/documentos/${id}/anular`, cuerpo: { motivo }, aviso: "Documento anulado." });
    },
  };

  const etapas = resumen.data?.etapas ?? [];
  const aprobada = (e: Etapa) => !!etapas.find((x) => x.etapa === e)?.documentos.some((d) => d.estado === "aprobado");
  const previasOk = (e: EtapaEstado) => e.previas.every(aprobada);
  const esperar = (e: EtapaEstado) => (previasOk(e) ? "" : "Espera a que se apruebe la etapa anterior.");
  const bloqueoFI = (e: EtapaEstado) =>
    esperar(e) ||
    (!resumen.data?.validacion.valida ? "Necesita una factura que coincida con la liquidación aprobada." : "") ||
    (!provision.codigo.trim() || !provision.monto.trim() ? "Escribe el código y el monto de la provisión de SAP." : "");

  return (
    <>
      <header className="mb-5.5 flex flex-wrap items-end justify-between gap-6">
        <div>
          <h1 className={cn(titulo, "first-letter:uppercase")}>Cierre de {nombreMes(mes)}</h1>
          <p className="mt-1.5 max-w-[66ch] text-tinta-2">
            Cada etapa se aprueba en orden y nadie aprueba lo que preparó. Lo aprobado no se edita: para corregir se anula con un motivo y se prepara otra
            vez.
          </p>
        </div>
        <SelectorBancoMes />
      </header>

      <div aria-live="polite">
        {accion.isError && <p role="alert" className={cn(avisoError, "mb-4")}>{accion.error.message}</p>}
        {aviso && !accion.isError && (
          <p role="status" className="mb-4 rounded-control border border-ok bg-ok-fondo px-3 py-2.5 font-medium text-ok">
            {aviso}
          </p>
        )}
      </div>
      {resumen.isError && <p role="alert" className={avisoError}>{resumen.error.message}</p>}

      <ol className="flex flex-col gap-4">
        {etapas.map((e, i) => (
          <li key={e.etapa}>
            <section aria-labelledby={`t-${e.etapa}`} className={cn(panel, !previasOk(e) && !e.documentos.length && "opacity-80")}>
              <header className="border-b border-borde px-4.5 py-3.5">
                <h2 id={`t-${e.etapa}`} className="text-base font-bold">
                  {i + 1}. {e.nombre}
                </h2>
                <p className="mt-1 max-w-[80ch] text-sm text-tinta-2">{DESCRIPCION[e.etapa]}</p>
              </header>
              <div className={cn("p-4.5", e.etapa === "iou" && "grid grid-cols-2 gap-6 max-lg:grid-cols-1")}>
                {e.etapa === "iou" ? (
                  ["tiempo_aire", "paquetes"].map((p) => <Bloque key={p} etapa={e} producto={p} bloqueo={esperar(e)} a={a} />)
                ) : e.etapa === "fi" ? (
                  <Bloque
                    etapa={e}
                    producto={null}
                    bloqueo={bloqueoFI(e)}
                    a={a}
                    extra={{ codigo_provision: provision.codigo, monto_provision: provision.monto }}
                    antesDePreparar={
                      puede(yo.data, "cierre.preparar") && (
                        <div className="grid max-w-xl grid-cols-2 gap-3">
                          <div>
                            <label htmlFor="provision-codigo" className="mb-1 block text-xs font-medium">Código de provisión SAP</label>
                            <input id="provision-codigo" name="codigo_provision" autoComplete="off" value={provision.codigo} onChange={(x) => setProvision({ ...provision, codigo: x.target.value })} className={cn(entrada, "font-mono")} />
                          </div>
                          <div>
                            <label htmlFor="provision-monto" className="mb-1 block text-xs font-medium">Monto de la provisión</label>
                            <input id="provision-monto" name="monto_provision" inputMode="decimal" autoComplete="off" placeholder="Ej.: 30.000,00…" value={provision.monto} onChange={(x) => setProvision({ ...provision, monto: x.target.value })} className={cn(entrada, "font-mono")} />
                          </div>
                        </div>
                      )
                    }
                  />
                ) : (
                  <div className="flex flex-col gap-4">
                    <Bloque etapa={e} producto={null} bloqueo={esperar(e)} a={a} />
                    {e.etapa === "liquidacion" && aprobada("liquidacion") && resumen.data && (
                      <Factura resumen={resumen.data} bancoId={bancoId} mes={mes} puedePreparar={puede(yo.data, "cierre.preparar")} alGuardar={refrescar} />
                    )}
                  </div>
                )}
              </div>
            </section>
          </li>
        ))}
      </ol>
    </>
  );
}
