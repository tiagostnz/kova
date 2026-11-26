import Link from "next/link"

import { cn } from "@/lib/utils"

/**
 * Logo "KOVA" no topo de todas as telas.
 *
 * O desenho é public/brand/kova.svg (a palavra em contorno vetorial). Ele entra como
 * MÁSCARA (utilitário brand-mark): o formato vem do SVG e a cor vem do token
 * --brand-fill, sólida no tema claro e com o degradê do pôster no escuro.
 * Assim a cor da logo continua sendo decidida no globals.css, não dentro do SVG.
 */
export function Logo({ className }: { className?: string }) {
  return (
    <Link
      href="/"
      aria-label="Kova, ir para o início"
      className={cn(
        "inline-flex items-center rounded-md focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-ring",
        className,
      )}
    >
      <span aria-hidden className="brand-mark h-[1.35rem]" />
    </Link>
  )
}
