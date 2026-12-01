"use client";

import { useQuery } from "@tanstack/react-query";
import { useParams } from "next/navigation";
import { BancoForm } from "@/components/bancos/banco-form";
import { apiGet } from "@/lib/api";
import type { Banco } from "@/lib/bancos";

export default function EditarBanco() {
  const { id } = useParams<{ id: string }>();
  const banco = useQuery({ queryKey: ["bancos", id], queryFn: () => apiGet<Banco>(`/bancos/${id}`) });

  if (banco.isPending) return <p className="text-tinta-2">Cargando banco…</p>;
  if (banco.isError) {
    return (
      <p role="alert" className="text-exc">
        {banco.error.message}
      </p>
    );
  }
  return <BancoForm banco={banco.data} />;
}
