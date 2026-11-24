import { describe, expect, it } from "vitest"

import { formatBRL, splitBRL } from "./money"

// O Intl separa "R$" do número com espaço não separável (U+00A0).
const nbsp = " "

describe("formatBRL", () => {
  it("formata centavos em reais no padrão brasileiro", () => {
    expect(formatBRL(124730)).toBe(`R$${nbsp}1.247,30`)
    expect(formatBRL(5)).toBe(`R$${nbsp}0,05`)
    expect(formatBRL(0)).toBe(`R$${nbsp}0,00`)
  })

  it("aguenta valores grandes sem erro de arredondamento", () => {
    expect(formatBRL(123456789012)).toBe(`R$${nbsp}1.234.567.890,12`)
  })
})

describe("splitBRL", () => {
  it("separa moeda, parte inteira e centavos", () => {
    expect(splitBRL(124730)).toEqual({ negative: false, currency: "R$", integer: "1.247", decimal: "30" })
  })

  it("marca valor negativo sem colocar o sinal nos pedaços", () => {
    expect(splitBRL(-3099)).toEqual({ negative: true, currency: "R$", integer: "30", decimal: "99" })
  })
})
