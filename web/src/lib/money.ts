// Dinheiro chega sempre em centavos inteiros (nunca float). Aqui formatamos e lemos o que a pessoa digita.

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

/** Maior valor que dá pra digitar: R$ 10 milhões (evita erro de digitação com zeros a mais). */
export const MAX_INPUT_CENTS = 1_000_000_000

/**
 * Lê o valor digitado no jeito brasileiro e devolve centavos, sem passar por float.
 * Aceita "30", "30,5", "1.234,56", "R$ 12,00" e também "12.50" (teclado sem vírgula).
 * Devolve null se não for um valor positivo com até 2 casas.
 */
export function parseBRL(input: string): number | null {
  const s = input.replace(/R\$/i, "").replace(/\s/g, "")
  let intPart: string
  let decPart = ""
  if (s.includes(",")) {
    // Vírgula é o decimal; ponto antes dela só pode ser milhar ("1.234,56").
    const [int, dec, ...rest] = s.split(",")
    if (rest.length > 0 || !/^\d{1,3}(\.\d{3})*$|^\d+$/.test(int)) return null
    intPart = int.replace(/\./g, "")
    decPart = dec
  } else if (/^\d{1,3}(\.\d{3})+$/.test(s)) {
    intPart = s.replace(/\./g, "") // "1.234" = mil duzentos e trinta e quatro
  } else {
    const [int, dec, ...rest] = s.split(".")
    if (rest.length > 0) return null
    intPart = int
    decPart = dec ?? ""
  }
  if (!/^\d+$/.test(intPart) || !/^\d{0,2}$/.test(decPart)) return null

  const cents = Number(intPart) * 100 + Number(decPart.padEnd(2, "0"))
  return cents > 0 && cents <= MAX_INPUT_CENTS ? cents : null
}
