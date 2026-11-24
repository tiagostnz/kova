import Link from "next/link"

import { cn } from "@/lib/utils"

/**
 * Logo "ANNONA" no topo de todas as telas.
 *
 * É texto na fonte de destaque (Unbounded). A cor vem do token --brand-fill:
 * tinta sólida no tema claro, degradê do pôster no escuro (utilitário text-brand).
 *
 * Quando existir uma logo desenhada, troque o <span> por um <svg> com
 * fill="currentColor" (claro) ou com o degradê dentro do próprio SVG.
 */
export function Logo({ className }: { className?: string }) {
  return (
    <Link
      href="/"
      aria-label="Annona, ir para o início"
      className={cn(
        "inline-flex items-center rounded-md focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-ring",
        className,
      )}
    >
      <span aria-hidden className="text-brand font-display text-[1.35rem] leading-none font-black tracking-[-0.06em]">
        ANNONA
      </span>
    </Link>
  )
}
