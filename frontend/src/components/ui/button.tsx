import { cva, type VariantProps } from "class-variance-authority";
import type { ButtonHTMLAttributes } from "react";
import { cn } from "@/lib/utils";

const button = cva(
  "inline-flex min-h-9 items-center justify-center gap-1.5 rounded-control border px-3.5 py-2 text-sm font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-50",
  {
    variants: {
      variant: {
        default: "border-borde bg-superficie text-tinta hover:border-tinta-2",
        primario: "border-primario bg-primario font-bold text-sobre-primario hover:brightness-110",
      },
    },
    defaultVariants: { variant: "default" },
  },
);

type Props = ButtonHTMLAttributes<HTMLButtonElement> & VariantProps<typeof button>;

export function Button({ className, variant, type = "button", ...props }: Props) {
  return <button type={type} className={cn(button({ variant }), className)} {...props} />;
}
