import type { NextConfig } from "next";

// El navegador llama a /api/* en el mismo origen y Next lo reenvía al backend.
// Así no hace falta CORS y el backend no se expone directamente. La CSP la pone src/middleware.ts.
const backend = process.env.BACKEND_URL ?? "http://127.0.0.1:8090";

const config: NextConfig = {
  poweredByHeader: false,
  // Para la imagen Docker: un servidor autocontenido con solo lo necesario.
  output: process.env.NEXT_STANDALONE === "1" ? "standalone" : undefined,
  // Cuadre no usa next/image: se apaga el optimizador y con él su superficie de ataque.
  images: { unoptimized: true },
  experimental: {
    // El proxy hacia el backend corta en silencio los cuerpos de más de 10 MB: un archivo de
    // carga se rompería. Se deja pasar algo más que el límite del backend (25 MB), que es quien rechaza.
    middlewareClientMaxBodySize: "27mb",
  },
  async rewrites() {
    return [{ source: "/api/:path*", destination: `${backend}/api/:path*` }];
  },
  async headers() {
    return [
      {
        source: "/:path*",
        headers: [
          { key: "X-Content-Type-Options", value: "nosniff" },
          { key: "X-Frame-Options", value: "DENY" },
          { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
          { key: "Permissions-Policy", value: "camera=(), microphone=(), geolocation=()" },
          // Los navegadores la ignoran por HTTP; en producción, detrás de TLS, fija HTTPS por un año.
          { key: "Strict-Transport-Security", value: "max-age=31536000; includeSubDomains" },
        ],
      },
    ];
  },
};

export default config;
