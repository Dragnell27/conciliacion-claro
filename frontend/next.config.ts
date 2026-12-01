import type { NextConfig } from "next";

// El navegador llama a /api/* en el mismo origen y Next lo reenvía al backend.
// Así no hace falta CORS y el backend solo escucha en 127.0.0.1.
const backend = process.env.BACKEND_URL ?? "http://127.0.0.1:8090";

const config: NextConfig = {
  poweredByHeader: false,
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
        ],
      },
    ];
  },
};

export default config;
