"use client";

import { useQuery } from "@tanstack/react-query";
import { apiGet } from "@/lib/api";

export type Permiso =
  | "bancos.ver"
  | "bancos.editar"
  | "auditoria.ver"
  | "usuarios.gestionar"
  | "cargas.ver"
  | "cargas.cargar"
  | "conciliacion.ver"
  | "conciliacion.ejecutar"
  | "excepciones.gestionar"
  | "retenciones.registrar"
  | "feriados.editar"
  | "cierre.preparar"
  | "cierre.aprobar"
  | "cierre.anular";

export type Yo = {
  id: string;
  usuario: string;
  nombre: string;
  rol: "analista" | "jefa_tesoreria" | "gerente" | "administrador";
  permisos: Permiso[];
};

export const ROL_ETIQUETA: Record<Yo["rol"], string> = {
  analista: "Analista de Tesorería",
  jefa_tesoreria: "Jefa de Tesorería",
  gerente: "Gerente",
  administrador: "Administrador",
};

// El servidor decide qué se puede hacer; esto solo sirve para ocultar lo que no aplica.
export function useYo() {
  return useQuery({ queryKey: ["yo"], queryFn: () => apiGet<Yo>("/auth/yo"), retry: false, staleTime: 60_000 });
}

export const puede = (yo: Yo | undefined, p: Permiso) => !!yo?.permisos.includes(p);
