"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useState, type FormEvent, type ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { Estado } from "@/components/ui/estado";
import { apiPost, apiPut, ApiRequestError } from "@/lib/api";
import { aNumero, aTexto, type Banco, type BancoEntrada } from "@/lib/bancos";
import { puede, useYo } from "@/lib/sesion";

const VACIO: Banco = {
  id: "",
  nombre: "",
  codigo_axis: "",
  banco_pagador: null,
  cuenta_receptora: null,
  texto_extracto: null,
  comision_pct: null,
  tolerancia_usd: 0.05,
  regla_dos_creditos: "menor_tiempo_aire",
  entrega_linea: "manual",
  divisor_13_digitos: null,
  divisor_14_digitos: null,
  correo_liquidacion: null,
  correo_retenciones: null,
  activo: true,
  iva_pct: 15,
  ret_renta_pct: 2.75,
  ret_iva_pct: 20,
  cuenta_contable: null,
  centro_costo: null,
  numero_anexo: null,
  cuenta_ajuste: null,
  tolerancia_iou: 0.1,
};

const entrada =
  "min-h-9 w-full rounded-control border border-borde bg-superficie px-2.5 py-2 hover:border-tinta-2 disabled:opacity-70";

type CampoProps = { id: string; etiqueta: string; ayuda?: string; error?: string; porConfirmar?: boolean; children: ReactNode };

function Campo({ id, etiqueta, ayuda, error, porConfirmar, children }: CampoProps) {
  return (
    <div className="mb-3.5">
      <label htmlFor={id} className="mb-1 block font-medium">
        {etiqueta}
      </label>
      {children}
      {porConfirmar && (
        <div className="mt-1">
          <Estado tipo="proceso">Por confirmar</Estado>
        </div>
      )}
      {error ? (
        <p id={`${id}-error`} className="mt-1 text-xs text-exc">
          {error}
        </p>
      ) : (
        ayuda && <p className="mt-1 text-xs text-tinta-2">{ayuda}</p>
      )}
    </div>
  );
}

function Seccion({ titulo, children }: { titulo: string; children: ReactNode }) {
  return (
    <section aria-label={titulo} className="rounded-panel border border-borde bg-superficie">
      <h2 className="border-b border-borde px-4.5 py-3.5 text-base font-bold">{titulo}</h2>
      <div className="p-4.5">{children}</div>
    </section>
  );
}

// Formulario de parametrización (RF-01). Si no hay permiso de edición, se muestra en solo lectura.
export function BancoForm({ banco }: { banco?: Banco }) {
  const router = useRouter();
  const cliente = useQueryClient();
  const yo = useYo();
  const editable = puede(yo.data, "bancos.editar");
  const inicial = banco ?? VACIO;

  const [v, setV] = useState({
    nombre: inicial.nombre,
    codigo_axis: inicial.codigo_axis,
    banco_pagador: inicial.banco_pagador ?? "",
    cuenta_receptora: inicial.cuenta_receptora ?? "",
    texto_extracto: inicial.texto_extracto ?? "",
    comision_pct: aTexto(inicial.comision_pct),
    tolerancia_usd: aTexto(inicial.tolerancia_usd),
    regla_dos_creditos: inicial.regla_dos_creditos,
    entrega_linea: inicial.entrega_linea,
    divisor_13_digitos: aTexto(inicial.divisor_13_digitos),
    divisor_14_digitos: aTexto(inicial.divisor_14_digitos),
    correo_liquidacion: inicial.correo_liquidacion ?? "",
    correo_retenciones: inicial.correo_retenciones ?? "",
    activo: inicial.activo,
    iva_pct: aTexto(inicial.iva_pct),
    ret_renta_pct: aTexto(inicial.ret_renta_pct),
    ret_iva_pct: aTexto(inicial.ret_iva_pct),
    cuenta_contable: inicial.cuenta_contable ?? "",
    centro_costo: inicial.centro_costo ?? "",
    numero_anexo: inicial.numero_anexo ?? "",
    cuenta_ajuste: inicial.cuenta_ajuste ?? "",
    tolerancia_iou: aTexto(inicial.tolerancia_iou),
  });
  const [errores, setErrores] = useState<Record<string, string>>({});
  const set = <K extends keyof typeof v>(k: K, valor: (typeof v)[K]) => setV((p) => ({ ...p, [k]: valor }));

  const guardar = useMutation({
    mutationFn: (e: BancoEntrada) => (banco ? apiPut<Banco>(`/bancos/${banco.id}`, e) : apiPost<Banco>("/bancos", e)),
    onSuccess: async () => {
      await cliente.invalidateQueries({ queryKey: ["bancos"] });
      router.push("/bancos");
    },
    onError: (e) => setErrores(e instanceof ApiRequestError ? e.campos : {}),
  });

  function enviar(ev: FormEvent) {
    ev.preventDefault();
    const nums = {
      comision_pct: aNumero(v.comision_pct),
      tolerancia_usd: aNumero(v.tolerancia_usd),
      divisor_13_digitos: aNumero(v.divisor_13_digitos),
      divisor_14_digitos: aNumero(v.divisor_14_digitos),
      iva_pct: aNumero(v.iva_pct),
      ret_renta_pct: aNumero(v.ret_renta_pct),
      ret_iva_pct: aNumero(v.ret_iva_pct),
      tolerancia_iou: aNumero(v.tolerancia_iou),
    };
    const malos = Object.fromEntries(
      Object.entries(nums).filter(([, n]) => n === "invalido").map(([k]) => [k, "Escribe un número, por ejemplo 7,5."]),
    );
    if (v.tolerancia_usd.trim() === "") malos.tolerancia_usd = "La tolerancia es obligatoria.";
    for (const k of ["iva_pct", "ret_renta_pct", "ret_iva_pct"] as const) if (v[k].trim() === "") malos[k] = "El porcentaje es obligatorio.";
    if (Object.keys(malos).length) {
      setErrores(malos);
      return;
    }
    setErrores({});
    guardar.mutate({
      ...v,
      comision_pct: nums.comision_pct as number | null,
      tolerancia_usd: nums.tolerancia_usd as number,
      divisor_13_digitos: nums.divisor_13_digitos as number | null,
      divisor_14_digitos: nums.divisor_14_digitos as number | null,
      iva_pct: nums.iva_pct as number,
      ret_renta_pct: nums.ret_renta_pct as number,
      ret_iva_pct: nums.ret_iva_pct as number,
      tolerancia_iou: (nums.tolerancia_iou ?? 0) as number,
    });
  }

  const dis = !editable || guardar.isPending;
  const err = (k: string) => errores[k];

  return (
    <form onSubmit={enviar} noValidate>
      <header className="mb-5.5 flex flex-wrap items-end justify-between gap-6">
        <div>
          <h1 className="text-[28px] leading-tight font-bold tracking-tight">{banco ? banco.nombre : "Agregar banco"}</h1>
          <p className="mt-1.5 max-w-[62ch] text-tinta-2">
            Estos valores gobiernan la conciliación del banco.
            {!editable && " Solo un administrador puede cambiarlos."}
          </p>
        </div>
        {editable && (
          <Button type="submit" variant="primario" disabled={dis}>
            {guardar.isPending ? "Guardando…" : "Guardar cambios"}
          </Button>
        )}
      </header>

      <div aria-live="polite">
        {guardar.isError && !Object.keys(errores).length && (
          <p role="alert" className="mb-4 rounded-control border border-exc bg-exc-fondo px-3 py-2.5 font-medium text-exc">
            {guardar.error.message}
          </p>
        )}
        {Object.keys(errores).length > 0 && (
          <p role="alert" className="mb-4 rounded-control border border-exc bg-exc-fondo px-3 py-2.5 font-medium text-exc">
            Revisa los campos marcados.
          </p>
        )}
      </div>

      <div className="grid grid-cols-2 gap-4.5 max-lg:grid-cols-1">
        <Seccion titulo="Identificación">
          <Campo id="nombre" etiqueta="Nombre" error={err("nombre")}>
            <input id="nombre" name="nombre" autoComplete="off" disabled={dis} value={v.nombre} onChange={(e) => set("nombre", e.target.value)} aria-invalid={!!err("nombre")} aria-describedby={err("nombre") ? "nombre-error" : undefined} className={entrada} />
          </Campo>
          <Campo id="codigo_axis" etiqueta="Código en Axis" ayuda="Letras mayúsculas, números o guion bajo." error={err("codigo_axis")}>
            <input id="codigo_axis" name="codigo_axis" autoComplete="off" spellCheck={false} disabled={dis} value={v.codigo_axis} onChange={(e) => set("codigo_axis", e.target.value)} aria-invalid={!!err("codigo_axis")} aria-describedby={err("codigo_axis") ? "codigo_axis-error" : undefined} className={`${entrada} font-mono`} />
          </Campo>
          <Campo id="banco_pagador" etiqueta="Banco por el que paga" porConfirmar={!v.banco_pagador} error={err("banco_pagador")}>
            <input id="banco_pagador" name="banco_pagador" autoComplete="off" disabled={dis} value={v.banco_pagador} onChange={(e) => set("banco_pagador", e.target.value)} className={entrada} />
          </Campo>
          <Campo id="cuenta_receptora" etiqueta="Cuenta receptora" porConfirmar={!v.cuenta_receptora} error={err("cuenta_receptora")}>
            <input id="cuenta_receptora" name="cuenta_receptora" autoComplete="off" disabled={dis} value={v.cuenta_receptora} onChange={(e) => set("cuenta_receptora", e.target.value)} className={entrada} />
          </Campo>
          <Campo id="texto_extracto" etiqueta="Texto para buscar en el extracto" ayuda="Se filtra la columna Información adicional con este texto." porConfirmar={!v.texto_extracto} error={err("texto_extracto")}>
            <input id="texto_extracto" name="texto_extracto" autoComplete="off" disabled={dis} value={v.texto_extracto} onChange={(e) => set("texto_extracto", e.target.value)} className={entrada} />
          </Campo>
          <label className="flex items-center gap-2 font-medium">
            <input type="checkbox" name="activo" disabled={dis} checked={v.activo} onChange={(e) => set("activo", e.target.checked)} />
            Banco activo
          </label>
        </Seccion>

        <Seccion titulo="Reglas de cálculo">
          <Campo id="comision_pct" etiqueta="Comisión (%)" porConfirmar={!v.comision_pct} error={err("comision_pct")}>
            <input id="comision_pct" name="comision_pct" inputMode="decimal" autoComplete="off" disabled={dis} value={v.comision_pct} onChange={(e) => set("comision_pct", e.target.value)} aria-invalid={!!err("comision_pct")} className={`${entrada} font-mono`} />
          </Campo>
          <Campo id="tolerancia_usd" etiqueta="Tolerancia de diferencia (USD)" ayuda="Valor inicial; la jefa de Tesorería lo ajusta según el criterio de Claro." error={err("tolerancia_usd")}>
            <input id="tolerancia_usd" name="tolerancia_usd" inputMode="decimal" autoComplete="off" disabled={dis} value={v.tolerancia_usd} onChange={(e) => set("tolerancia_usd", e.target.value)} aria-invalid={!!err("tolerancia_usd")} className={`${entrada} font-mono`} />
          </Campo>
          <Campo id="regla_dos_creditos" etiqueta="Regla de dos créditos por día" ayuda="Observada en JEP; falta validar en los otros bancos." error={err("regla_dos_creditos")}>
            <select id="regla_dos_creditos" name="regla_dos_creditos" disabled={dis} value={v.regla_dos_creditos} onChange={(e) => set("regla_dos_creditos", e.target.value as Banco["regla_dos_creditos"])} className={entrada}>
              <option value="menor_tiempo_aire">El menor es Tiempo aire y el mayor es Paquetes</option>
              <option value="texto_extracto">Identificar por el texto del extracto</option>
            </select>
          </Campo>
          <div className="grid grid-cols-3 gap-3">
            {(
              [
                ["iva_pct", "IVA (%)"],
                ["ret_renta_pct", "Retención renta (%)"],
                ["ret_iva_pct", "Retención IVA (%)"],
              ] as const
            ).map(([k, etiqueta]) => (
              <Campo key={k} id={k} etiqueta={etiqueta} error={err(k)}>
                <input id={k} name={k} inputMode="decimal" autoComplete="off" disabled={dis} value={v[k]} onChange={(e) => set(k, e.target.value)} aria-invalid={!!err(k)} className={`${entrada} font-mono`} />
              </Campo>
            ))}
          </div>
          <p className="text-xs text-tinta-2">Las retenciones se calculan sobre la base sin IVA (renta) y sobre el IVA. Por confirmar con Claro si cambian por banco.</p>
        </Seccion>

        <Seccion titulo="Archivo línea a línea">
          <Campo id="entrega_linea" etiqueta="Entrega" error={err("entrega_linea")}>
            <select id="entrega_linea" name="entrega_linea" disabled={dis} value={v.entrega_linea} onChange={(e) => set("entrega_linea", e.target.value as Banco["entrega_linea"])} className={entrada}>
              <option value="manual">Carga manual (piloto)</option>
              <option value="sftp">SFTP</option>
            </select>
          </Campo>
          <Campo id="divisor_13_digitos" etiqueta="Divisor del monto de 13 dígitos" ayuda="Se define con archivos de muestra del banco." porConfirmar={!v.divisor_13_digitos} error={err("divisor_13_digitos")}>
            <input id="divisor_13_digitos" name="divisor_13_digitos" inputMode="decimal" autoComplete="off" disabled={dis} value={v.divisor_13_digitos} onChange={(e) => set("divisor_13_digitos", e.target.value)} className={`${entrada} font-mono`} />
          </Campo>
          <Campo id="divisor_14_digitos" etiqueta="Divisor del monto de 14 dígitos" porConfirmar={!v.divisor_14_digitos} error={err("divisor_14_digitos")}>
            <input id="divisor_14_digitos" name="divisor_14_digitos" inputMode="decimal" autoComplete="off" disabled={dis} value={v.divisor_14_digitos} onChange={(e) => set("divisor_14_digitos", e.target.value)} className={`${entrada} font-mono`} />
          </Campo>
        </Seccion>

        <Seccion titulo="Notificaciones">
          <Campo id="correo_liquidacion" etiqueta="Correo para la liquidación" porConfirmar={!v.correo_liquidacion} error={err("correo_liquidacion")}>
            <input id="correo_liquidacion" name="correo_liquidacion" type="email" autoComplete="off" spellCheck={false} placeholder="Ej.: tesoreria@banco.ejemplo…" disabled={dis} value={v.correo_liquidacion} onChange={(e) => set("correo_liquidacion", e.target.value)} className={entrada} />
          </Campo>
          <Campo id="correo_retenciones" etiqueta="Correo para retenciones" porConfirmar={!v.correo_retenciones} error={err("correo_retenciones")}>
            <input id="correo_retenciones" name="correo_retenciones" type="email" autoComplete="off" spellCheck={false} placeholder="Ej.: retenciones@banco.ejemplo…" disabled={dis} value={v.correo_retenciones} onChange={(e) => set("correo_retenciones", e.target.value)} className={entrada} />
          </Campo>
          <p className="text-xs text-tinta-2">Las credenciales de SFTP, SAP y DocuSign no se guardan aquí: viven en la bóveda.</p>
        </Seccion>

        <Seccion titulo="Contabilidad (IOU y formulario FI)">
          <div className="grid grid-cols-2 gap-x-3">
            {(
              [
                ["cuenta_contable", "Cuenta contable"],
                ["centro_costo", "Centro de costo"],
                ["numero_anexo", "Número de anexo"],
                ["cuenta_ajuste", "Cuenta de ajuste del IOU"],
              ] as const
            ).map(([k, etiqueta]) => (
              <Campo key={k} id={k} etiqueta={etiqueta} porConfirmar={!v[k]} error={err(k)}>
                <input id={k} name={k} autoComplete="off" spellCheck={false} disabled={dis} value={v[k]} onChange={(e) => set(k, e.target.value)} className={`${entrada} font-mono`} />
              </Campo>
            ))}
          </div>
          <Campo id="tolerancia_iou" etiqueta="Tolerancia del IOU (USD)" ayuda="Diferencia máxima sin explicar que va a la cuenta de ajuste." error={err("tolerancia_iou")}>
            <input id="tolerancia_iou" name="tolerancia_iou" inputMode="decimal" autoComplete="off" disabled={dis} value={v.tolerancia_iou} onChange={(e) => set("tolerancia_iou", e.target.value)} className={`${entrada} font-mono`} />
          </Campo>
        </Seccion>
      </div>
    </form>
  );
}
