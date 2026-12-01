import type { Metadata, Viewport } from "next";
import { Hanken_Grotesk, Spline_Sans_Mono } from "next/font/google";
import { cookies } from "next/headers";
import type { ReactNode } from "react";
import { Providers } from "@/components/providers";
import { Riel } from "@/components/shell/riel";
import "./globals.css";

const hanken = Hanken_Grotesk({ subsets: ["latin"], variable: "--font-hanken", display: "swap" });
const splineMono = Spline_Sans_Mono({ subsets: ["latin"], variable: "--font-spline-mono", display: "swap" });

export const metadata: Metadata = { title: "Cuadre", description: "Conciliación, compensación y liquidación" };
export const viewport: Viewport = { themeColor: "#123D38" };

export default async function RootLayout({ children }: { children: ReactNode }) {
  const tema = (await cookies()).get("tema")?.value === "oscuro" ? "oscuro" : "claro";
  return (
    <html lang="es" data-tema={tema} className={`${hanken.variable} ${splineMono.variable}`}>
      <body>
        <a
          href="#contenido"
          className="absolute -top-12 left-2 z-10 rounded-control bg-marcador px-3.5 py-2 font-bold text-sobre-marcador focus:top-2"
        >
          Saltar al contenido
        </a>
        <Providers>
          <div className="grid min-h-screen grid-cols-[232px_1fr] max-md:grid-cols-1">
            <Riel />
            <main id="contenido" className="min-w-0 px-9 pt-7 pb-14 max-md:px-4">
              {children}
            </main>
          </div>
        </Providers>
      </body>
    </html>
  );
}
