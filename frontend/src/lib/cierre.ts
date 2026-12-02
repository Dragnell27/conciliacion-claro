import type { Yo } from "@/lib/sesion";

export type Etapa = "conciliacion" | "iou" | "liquidacion" | "fi";
type Rol = Yo["rol"];

export type Documento = {
  id: string;
  etapa: Etapa;
  producto: "tiempo_aire" | "paquetes" | null;
  // El contenido es la foto de lo que se aprueba; su forma depende de la etapa.
  contenido: Record<string, unknown>;
  formato: "xlsx" | "pdf" | null;
  sha256: string;
  estado: "en_revision" | "aprobado" | "anulado";
  preparado_por: string;
  preparado_por_id: string;
  preparado_en: string;
  motivo_anulacion: string | null;
  anulado_por: string | null;
  anulado_en: string | null;
  aprobaciones: { rol: Rol; usuario: string; aprobado_en: string }[];
  faltan: Rol[];
};

export type EtapaEstado = { etapa: Etapa; nombre: string; requeridos: Rol[]; previas: Etapa[]; documentos: Documento[] };

export type Resumen = {
  etapas: EtapaEstado[];
  factura: { id: string; numero: string; fecha: string; subtotal: number; iva: number; total: number } | null;
  validacion: { valida: boolean; diferencias: string[]; hay_liquidacion_aprobada: boolean };
};

export const DESCRIPCION: Record<Etapa, string> = {
  conciliacion: "Se aprueba la última conciliación del mes, sin pendientes ni excepciones abiertas. Después ya no se puede volver a conciliar sin anularla.",
  iou: "Layout para Contabilidad por producto: créditos con asignación, retenciones con número y CxC del mayor de SAP. Las diferencias aceptadas y los redondeos van a la cuenta de ajuste.",
  liquidacion: "Detalle diario de ventas, comisión del banco sobre la venta neta, IVA y total. Se envía en PDF al banco, que tiene un día para facturar.",
  fi: "Formulario de pago con la factura validada, la cuenta contable, el centro de costo y la provisión de SAP. Orden de firma en DocuSign: FI, factura y liquidación.",
};

/** Documento vigente (no anulado) de una etapa y producto. */
export const vigente = (e: EtapaEstado, producto: string | null = null) =>
  e.documentos.find((d) => d.estado !== "anulado" && d.producto === producto);
