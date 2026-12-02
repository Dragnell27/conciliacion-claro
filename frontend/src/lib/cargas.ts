export type Fuente = "rcc" | "extracto" | "mayor";

export type Lote = {
  id: string;
  banco_id: string;
  banco: string;
  fuente: Fuente;
  nombre_archivo: string;
  formato: string;
  tamano_bytes: number;
  filas_leidas: number;
  filas_validas: number;
  filas_error: number;
  omitidas: Record<string, number>;
  totales_centavos: Record<string, number>;
  fecha_desde: string | null;
  fecha_hasta: string | null;
  estado: "borrador" | "confirmado" | "descartado";
  cargado_por: string;
  cargado_en: string;
};

export type ErrorFila = { fila: number; columna: string; mensaje: string };

export type Detalle = Lote & {
  muestra: Record<string, string | number | null>[];
  errores: ErrorFila[];
  superpuestos: Lote[];
};

export const FUENTES: Record<Fuente, { titulo: string; ayuda: string }> = {
  rcc: {
    titulo: "Ventas del sistema de Claro (RCC de Axis)",
    ayuda: "Reporte “Tarjetas facturadas a instituciones bancarias” del rango de fechas que vas a conciliar.",
  },
  extracto: {
    titulo: "Extracto del banco receptor",
    ayuda: "Estado de cuenta del mes. Se toman solo los créditos con el texto del banco en la información adicional.",
  },
  mayor: {
    titulo: "Mayor de cuentas por cobrar (SAP)",
    ayuda: "Partidas del deudor del mes. Se usan para el layout IOU; los cobros y compensaciones se omiten.",
  },
};

// Columnas de la muestra por fuente: clave que devuelve la API, título y si es una cifra.
export const COLUMNAS_MUESTRA: Record<Fuente, { clave: string; titulo: string; num?: boolean; fecha?: boolean }[]> = {
  rcc: [
    { clave: "fila", titulo: "Fila", num: true },
    { clave: "fecha", titulo: "Fecha", fecha: true },
    { clave: "hora", titulo: "Hora" },
    { clave: "autorizacion_banco", titulo: "Autorización", num: true },
    { clave: "valor", titulo: "Valor", num: true },
    { clave: "telefono", titulo: "Teléfono", num: true },
    { clave: "producto", titulo: "Producto" },
  ],
  extracto: [
    { clave: "fila", titulo: "Fila", num: true },
    { clave: "fecha_valor", titulo: "Fecha valor", fecha: true },
    { clave: "num_documento", titulo: "Nº documento", num: true },
    { clave: "info_adicional", titulo: "Información adicional" },
    { clave: "asignacion", titulo: "Asignación", num: true },
    { clave: "importe", titulo: "Importe", num: true },
  ],
  mayor: [
    { clave: "fila", titulo: "Fila", num: true },
    { clave: "num_documento", titulo: "Nº documento", num: true },
    { clave: "fecha", titulo: "Fecha", fecha: true },
    { clave: "asignacion", titulo: "Asignación" },
    { clave: "texto", titulo: "Texto" },
    { clave: "importe", titulo: "Importe", num: true },
  ],
};

export const PRODUCTO: Record<string, string> = { tiempo_aire: "Tiempo aire", paquetes: "Paquetes", creditos: "Créditos", cxc: "CxC" };

const formatoMonto = new Intl.NumberFormat("es-EC", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
const formatoEntero = new Intl.NumberFormat("es-EC");
const formatoFechaHora = new Intl.DateTimeFormat("es-EC", { dateStyle: "short", timeStyle: "short" });

export const monto = (n: number | string) => formatoMonto.format(Number(n));
export const montoCentavos = (c: number) => `USD ${formatoMonto.format(c / 100)}`;
export const entero = (n: number) => formatoEntero.format(n);
export const fechaHora = (iso: string) => formatoFechaHora.format(new Date(iso));

// Las fechas llegan como AAAA-MM-DD; se muestran día/mes/año sin pasar por Date (evita corrimientos de zona horaria).
export const fecha = (iso: string | null) => (iso ? iso.split("-").reverse().join("/") : "");
