import { createElement } from "react"

import { iconFor } from "@/lib/icons"
import { cn } from "@/lib/utils"

/**
 * Ícone de conta/categoria/caixinha dentro do selo com contorno.
 * Decorativo: o nome da conta sempre aparece em texto ao lado.
 */
export function AccountIcon({ name, className }: { name: string | null | undefined; className?: string }) {
  return (
    <span
      aria-hidden
      className={cn(
        "flex size-10 shrink-0 items-center justify-center rounded-lg ink-border border-border bg-muted text-foreground",
        className,
      )}
    >
      {/*
       * createElement em vez de <Icon />: o componente vem de uma tabela (icons.ts),
       * e a regra react-hooks/static-components não deixa "criar" componente no render.
       */}
      {createElement(iconFor(name), { className: "size-[1.15rem]", strokeWidth: 1.75 })}
    </span>
  )
}
