// Compra parcelada no cartão, do lado da tela. A regra que vale é a da API
// (api/internal/installment): aqui é só pra mostrar "3x de R$ 33,33" antes de salvar.

import { formatBRL } from "@/lib/money"

/** Opções do "Em quantas vezes" (1 = à vista). A API aceita até 48x; a tela mostra até 24x. */
export const INSTALLMENT_OPTIONS = Array.from({ length: 24 }, (_, i) => i + 1)

/** Divide igual; os centavos que sobram vão na última parcela (igual à API). */
export function splitCents(totalCents: number, n: number): number[] {
  const each = Math.floor(totalCents / n)
  const out = Array.from({ length: n }, () => each)
  out[n - 1] += totalCents - each * n
  return out
}

/** "3x de R$ 33,33" ou, quando não divide certinho, "3x: R$ 33,33 e a última de R$ 33,34". */
export function installmentHint(totalCents: number, n: number): string {
  const parts = splitCents(totalCents, n)
  const first = parts[0]
  const last = parts[n - 1]
  if (first === last) return `${n}x de ${formatBRL(first)}`
  return `${n}x: ${formatBRL(first)} e a última de ${formatBRL(last)}`
}

/** "parcela 2 de 3" pra quem lê; a tela mostra "2/3". */
export function installmentLabel(t: { installment_number: number | null; installment_count: number | null }): string | null {
  if (t.installment_number === null || t.installment_count === null) return null
  return `parcela ${t.installment_number}/${t.installment_count}`
}
