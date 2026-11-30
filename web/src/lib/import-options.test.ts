import { describe, expect, it } from "vitest"

import type { Account } from "@/lib/api/types"
import { importableAccounts, optionGroups } from "./import-options"

const acc = (id: string, over: Partial<Account>): Account => ({
  id,
  name: id,
  kind: "asset",
  is_savings: false,
  icon: null,
  goal_cents: null,
  balance_cents: 0,
  system_key: null,
  ...over,
})

const accounts = [
  acc("nubank", { name: "Nubank" }),
  acc("cartao", { name: "Cartão", kind: "liability" }),
  acc("viagem", { name: "Viagem", is_savings: true }),
  acc("comida", { name: "Comida", kind: "expense" }),
  acc("transporte", { name: "Transporte", kind: "expense" }),
  acc("salario", { name: "Salário", kind: "income" }),
  acc("aclass", { name: "A classificar", kind: "expense", system_key: "unclassified_expense" }),
]

describe("importableAccounts", () => {
  it("só contas de dinheiro do dia a dia e cartões (caixinha não recebe extrato)", () => {
    expect(importableAccounts(accounts).map((a) => a.id)).toEqual(["nubank", "cartao"])
  })
})

describe("optionGroups", () => {
  it("numa saída, gastos vêm primeiro e a própria conta não aparece", () => {
    const groups = optionGroups(accounts, "nubank", -3290)
    expect(groups.map((g) => g.label)).toEqual(["Gastos", "Foi pra outra conta sua", "Entradas"])
    const all = groups.flatMap((g) => g.options.map((o) => o.value))
    expect(all).not.toContain("nubank")
  })

  it("numa entrada, entradas vêm primeiro", () => {
    expect(optionGroups(accounts, "nubank", 250000)[0].label).toBe("Entradas")
  })

  it("A classificar não vira opção (já é o padrão) e caixinha aparece com o nome", () => {
    const groups = optionGroups(accounts, "nubank", -100)
    const labels = groups.flatMap((g) => g.options.map((o) => o.label))
    expect(labels).not.toContain("A classificar")
    expect(labels).toContain("Caixinha Viagem")
  })
})
