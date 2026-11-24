// Dinheiro chega sempre em centavos inteiros (nunca float). Aqui só formatamos.

const brl = new Intl.NumberFormat("pt-BR", { style: "currency", currency: "BRL" })

/** 124730 → "R$ 1.247,30" */
export function formatBRL(cents: number): string {
  return brl.format(cents / 100)
}

export type MoneyParts = {
  negative: boolean
  currency: string // "R$"
  integer: string // "1.247"
  decimal: string // "30"
}

/**
 * Separa o valor em pedaços pra estilizar cada um (ex.: centavos menores no herói).
 * Usa formatToParts, então o separador de milhar é o do pt-BR mesmo.
 */
export function splitBRL(cents: number): MoneyParts {
  const parts = brl.formatToParts(Math.abs(cents) / 100)
  const pick = (type: Intl.NumberFormatPartTypes) =>
    parts.filter((p) => p.type === type).map((p) => p.value).join("")

  return {
    negative: cents < 0,
    currency: pick("currency"),
    integer: parts
      .filter((p) => p.type === "integer" || p.type === "group")
      .map((p) => p.value)
      .join(""),
    decimal: pick("fraction"),
  }
}
