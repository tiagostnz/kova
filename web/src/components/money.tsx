import { splitBRL } from "@/lib/money"
import { cn } from "@/lib/utils"

type Props = {
  cents: number
  /** Mostra "+" em valores positivos (ex.: "entrou"). */
  signed?: boolean
  className?: string
}

/** Valor em reais pra textos e listas. Números tabulares pra alinhar em coluna. */
export function Money({ cents, signed, className }: Props) {
  const { negative, currency, integer, decimal } = splitBRL(cents)
  const sign = negative ? "−" : signed && cents > 0 ? "+" : ""
  return (
    <span className={cn("tabular-nums whitespace-nowrap", className)}>
      {sign}
      {currency} {integer},{decimal}
    </span>
  )
}
