export type Banco = {
  id: string;
  nombre: string;
  codigo_axis: string;
  banco_pagador: string | null;
  cuenta_receptora: string | null;
  texto_extracto: string | null;
  comision_pct: number | null;
  tolerancia_usd: number;
  regla_dos_creditos: "menor_tiempo_aire" | "texto_extracto";
  entrega_linea: "manual" | "sftp";
  divisor_13_digitos: number | null;
  divisor_14_digitos: number | null;
  correo_liquidacion: string | null;
  correo_retenciones: string | null;
  activo: boolean;
  iva_pct: number;
  ret_renta_pct: number;
  ret_iva_pct: number;
  cuenta_contable: string | null;
  centro_costo: string | null;
  numero_anexo: string | null;
  cuenta_ajuste: string | null;
  tolerancia_iou: number;
};

export type BancoEntrada = Omit<Banco, "id">;

// Formato local: coma decimal. El servidor recibe números; vacío significa "por confirmar".
export const aTexto = (n: number | null) => (n === null ? "" : String(n).replace(".", ","));

export function aNumero(t: string): number | null | "invalido" {
  const limpio = t.trim().replace(",", ".");
  if (limpio === "") return null;
  const n = Number(limpio);
  return Number.isFinite(n) ? n : "invalido";
}
