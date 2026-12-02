export type CamposConError = Record<string, string>;

export class ApiRequestError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly campos: CamposConError = {},
    /** Filas con error de una planilla (importación de retenciones). */
    readonly filas: { fila: number; columna: string; mensaje: string }[] = [],
  ) {
    super(message);
  }
}

type ApiErrorBody = {
  error?: { code?: string; message?: string; campos?: CamposConError; filas?: { fila: number; columna: string; mensaje: string }[] };
};

// Llama al backend por el mismo origen (/api/*). El mensaje del backend ya es apto para
// mostrar: no incluye detalles internos, solo una referencia (ref: ...). La sesión viaja
// en una cookie HttpOnly; el JavaScript de la página nunca ve el token.
async function pedir<T>(method: string, path: string, body?: unknown): Promise<T> {
  const esForm = body instanceof FormData;
  const res = await fetch(`/api/v1${path}`, {
    method,
    // Con FormData el navegador pone el Content-Type multipart con su separador.
    headers: { Accept: "application/json", ...(body !== undefined && !esForm && { "Content-Type": "application/json" }) },
    body: body === undefined ? undefined : esForm ? body : JSON.stringify(body),
  });
  if (res.status === 204) return undefined as T;
  if (!res.ok) {
    const b = (await res.json().catch(() => ({}))) as ApiErrorBody;
    throw new ApiRequestError(
      b.error?.message ?? "El servicio no respondió. Inténtalo de nuevo.",
      res.status,
      b.error?.campos,
      b.error?.filas,
    );
  }
  // Algunas respuestas exitosas no traen cuerpo (201 al registrar): no se intenta leer JSON vacío.
  const texto = await res.text();
  return (texto ? JSON.parse(texto) : undefined) as T;
}

export const apiGet = <T>(path: string) => pedir<T>("GET", path);
export const apiPost = <T>(path: string, body?: unknown) => pedir<T>("POST", path, body ?? {});
export const apiPut = <T>(path: string, body: unknown) => pedir<T>("PUT", path, body);
export const apiSubir = <T>(path: string, form: FormData) => pedir<T>("POST", path, form);
export const apiDelete = (path: string) => pedir<void>("DELETE", path);
