import { useQuery } from "@tanstack/react-query";
import { apiGet } from "@/lib/api";
import { montoCentavos } from "@/lib/cargas";

export type EstadoDia = "ok" | "excepcion" | "pendiente";

export type CreditoAsignado = { lote_id: string; fila: number; fecha: string; asignacion: string; info: string; centavos: number };
export type RetencionAsignada = { id: string; numero: string; fecha: string; producto?: string; centavos: number };

export type DiaConciliado = {
  fecha_pago: string;
  producto: "tiempo_aire" | "paquetes";
  dias_venta: string[];
  ventas: number;
  total: number;
  base: number;
  iva: number;
  ret_renta: number;
  ret_iva: number;
  esperado_credito: number;
  esperado_retencion: number;
  credito: number;
  retencion: number;
  diferencia: number;
  creditos: CreditoAsignado[];
  retenciones: RetencionAsignada[];
  escenarios: string[];
  estado: EstadoDia;
  motivo: string | null;
};

export type Foto = {
  id: string;
  mes: string;
  ejecutada_en: string;
  ejecutada_por: string;
  parametros: { tolerancia_usd: number; iva_pct: number; ret_renta_pct: number; ret_iva_pct: number };
  sin_asignar: { creditos: CreditoAsignado[]; retenciones: RetencionAsignada[] };
  dias: DiaConciliado[];
};

export type Excepcion = {
  id: string;
  banco_id: string;
  banco: string;
  fecha_pago: string;
  producto: "tiempo_aire" | "paquetes";
  motivo: string;
  diferencia: number;
  estado: "abierta" | "resuelta";
  responsable: string | null;
  creada_en: string;
  resuelta_por: string | null;
  resuelta_en: string | null;
};

export type DetalleExcepcion = Excepcion & {
  dia: DiaConciliado | null;
  comentarios: { autor: string | null; texto: string; creado_en: string }[];
};

export const ESTADO_DIA: Record<EstadoDia, { tipo: "ok" | "exc" | "proceso"; texto: string }> = {
  ok: { tipo: "ok", texto: "Conciliado" },
  excepcion: { tipo: "exc", texto: "Excepción" },
  pendiente: { tipo: "proceso", texto: "Pendiente" },
};

export const mesActual = () => new Date().toISOString().slice(0, 7);

/** "2026-11" → "noviembre de 2026" */
export function nombreMes(mes: string) {
  const [a, m] = mes.split("-").map(Number);
  return new Intl.DateTimeFormat("es-EC", { month: "long", year: "numeric", timeZone: "UTC" }).format(Date.UTC(a, m - 1, 1));
}

/** Días de venta como rango corto: ["2026-11-27","2026-11-28","2026-11-29"] → "27 al 29/11". */
export function rangoDias(dias: string[]) {
  const corto = (d: string) => d.slice(8, 10) + "/" + d.slice(5, 7);
  if (dias.length === 1) return corto(dias[0]);
  return `${dias[0].slice(8, 10)} al ${corto(dias[dias.length - 1])}`;
}

export const cent = (c: number) => montoCentavos(c).replace("USD ", "");

/** Excepciones resueltas del banco: su diferencia quedó explicada y aceptada. Clave: "AAAA-MM-DD|producto". */
export function useAceptadas(bancoId: string) {
  const q = useQuery({
    queryKey: ["excepciones", bancoId, "resuelta"],
    queryFn: () => apiGet<{ excepciones: Excepcion[] }>(`/excepciones?banco_id=${encodeURIComponent(bancoId)}&estado=resuelta`),
    enabled: !!bancoId,
  });
  return new Set((q.data?.excepciones ?? []).map((x) => `${x.fecha_pago}|${x.producto}`));
}

/** Estado que ve la persona: una excepción resuelta con explicación cuenta como aceptada. */
export function estadoVisible(d: DiaConciliado, aceptadas: Set<string>): EstadoDia | "aceptada" {
  return d.estado === "excepcion" && aceptadas.has(`${d.fecha_pago}|${d.producto}`) ? "aceptada" : d.estado;
}
