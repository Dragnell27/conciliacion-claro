import { NextResponse, type NextRequest } from "next/server";

// Content-Security-Policy con un nonce por petición. Next aplica el nonce a sus propios scripts
// cuando lo encuentra en la cabecera CSP de la petición, así no hace falta 'unsafe-inline' en scripts.
// Los estilos sí lo llevan: Next inserta estilos que no siempre reciben nonce, y el riesgo de un
// estilo inyectado es mucho menor que el de un script.
export function middleware(req: NextRequest) {
  const nonce = Buffer.from(crypto.randomUUID()).toString("base64");
  const dev = process.env.NODE_ENV === "development";
  const csp = [
    "default-src 'self'",
    `script-src 'self' 'nonce-${nonce}' 'strict-dynamic'${dev ? " 'unsafe-eval'" : ""}`,
    "style-src 'self' 'unsafe-inline'",
    "img-src 'self' data:",
    "font-src 'self'",
    "connect-src 'self'",
    "object-src 'none'",
    "base-uri 'self'",
    "form-action 'self'",
    "frame-ancestors 'none'",
  ].join("; ");

  const cabeceras = new Headers(req.headers);
  cabeceras.set("x-nonce", nonce);
  cabeceras.set("Content-Security-Policy", csp);
  const res = NextResponse.next({ request: { headers: cabeceras } });
  res.headers.set("Content-Security-Policy", csp);
  return res;
}

// La API la responde el backend; los archivos estáticos de Next no necesitan nonce.
export const config = {
  matcher: [{ source: "/((?!api|_next/static|_next/image|favicon.ico).*)", missing: [{ type: "header", key: "next-router-prefetch" }] }],
};
