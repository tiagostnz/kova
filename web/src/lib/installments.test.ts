import { describe, expect, it } from "vitest"

import { installmentHint, installmentLabel, splitCents } from "./installments"

// O Intl põe espaço não separável depois do "R$".
const norm = (s: string) => s.replace(/\s/g, " ")

describe("splitCents", () => {
  it("põe os centavos que sobram na última, igual à API", () => {
    expect(splitCents(10000, 3)).toEqual([3333, 3333, 3334])
    expect(splitCents(120000, 12).every((v) => v === 10000)).toBe(true)
  })

  it("a soma bate com o total", () => {
    const parts = splitCents(99999, 7)
    expect(parts.reduce((a, b) => a + b, 0)).toBe(99999)
  })
})

describe("installmentHint", () => {
  it("mostra a parcela, e a última quando ela é diferente", () => {
    expect(norm(installmentHint(120000, 12))).toBe("12x de R$ 100,00")
    expect(norm(installmentHint(10000, 3))).toBe("3x: R$ 33,33 e a última de R$ 33,34")
  })
})

describe("installmentLabel", () => {
  it("só pra parcela", () => {
    expect(installmentLabel({ installment_number: 2, installment_count: 3 })).toBe("parcela 2/3")
    expect(installmentLabel({ installment_number: null, installment_count: null })).toBeNull()
  })
})
