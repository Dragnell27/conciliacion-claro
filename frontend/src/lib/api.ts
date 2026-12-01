type ApiError = { error?: { code?: string; message?: string } };

export class ApiRequestError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
  }
}

// Llama al backend por el mismo origen (/api/*). El mensaje del backend ya es
// apto para mostrar: no incluye detalles internos, solo una referencia (ref: ...).
export async function apiGet<T>(path: string): Promise<T> {
  const res = await fetch(`/api/v1${path}`, { headers: { Accept: "application/json" } });
  if (!res.ok) {
    const body = (await res.json().catch(() => ({}))) as ApiError;
    throw new ApiRequestError(body.error?.message ?? "El servicio no respondió. Inténtalo de nuevo.", res.status);
  }
  return (await res.json()) as T;
}
