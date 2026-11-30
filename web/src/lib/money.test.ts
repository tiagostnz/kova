import { describe, expect, it } from "vitest"

import { formatBRL, parseBRL, splitBRL } from "./money"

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

describe("parseBRL", () => {
  it("lê o jeito brasileiro de escrever dinheiro", () => {
    expect(parseBRL("30")).toBe(3000)
    expect(parseBRL("30,5")).toBe(3050)
    expect(parseBRL("30,05")).toBe(3005)
    expect(parseBRL("1.234,56")).toBe(123456)
    expect(parseBRL("R$ 12,00")).toBe(1200)
    expect(parseBRL(" 0,99 ")).toBe(99)
  })

  it("aceita ponto como decimal quando não parece milhar", () => {
    expect(parseBRL("12.50")).toBe(1250)
    expect(parseBRL("12.5")).toBe(1250)
    expect(parseBRL("1.234")).toBe(123400) // três dígitos depois do ponto: milhar
  })

  it("recusa o que não é um valor positivo com até 2 casas", () => {
    for (const bad of ["", "abc", "0", "0,00", "-5", "1,234", "1,2,3", "12.345,6.7", "1.23.4", "100000000,01"]) {
      expect(parseBRL(bad), bad).toBeNull()
    }
  })
})
