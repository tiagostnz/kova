import { describe, expect, it } from "vitest"

import type { Account, Transaction } from "@/lib/api/types"
import {
  canUndo,
  counterpartOf,
  groupByDay,
  isPlanned,
  isUnclassified,
  listed,
  monthLabel,
  monthTotals,
  parseMonth,
  shiftMonth,
} from "./extrato"

const tx = (over: Partial<Transaction>): Transaction => ({
  id: crypto.randomUUID(),
  occurred_on: "2026-11-10",
  description: "",
  type: "expense",
  amount_cents: 1000,
  from_account_id: "nubank",
  to_account_id: "comida",
  to_savings: false,
  source: "import",
  statement_account_id: "nubank",
  mirror_account_id: null,
  reverses_id: null,
  reversed: false,
  installment_plan_id: null,
  installment_number: null,
  installment_count: null,
  ...over,
})

describe("meses", () => {
  it("lê o ?mes= e cai no mês de hoje se vier lixo", () => {
    expect(parseMonth("2026-03", "2026-11-30")).toBe("2026-03")
    expect(parseMonth("2026-13", "2026-11-30")).toBe("2026-11")
    expect(parseMonth(undefined, "2026-11-30")).toBe("2026-11")
    expect(parseMonth(["2026-03"], "2026-11-30")).toBe("2026-11")
  })

  it("anda pra frente e pra trás virando o ano", () => {
    expect(shiftMonth("2026-12", 1)).toBe("2027-01")
    expect(shiftMonth("2026-01", -1)).toBe("2025-12")
  })

  it("escreve o mês por extenso", () => {
    expect(monthLabel("2026-11")).toBe("novembro de 2026")
  })
})

describe("monthTotals", () => {
  it("transferência não conta e estorno diminui o que saiu", () => {
    const totals = monthTotals([
      tx({ type: "income", amount_cents: 250000 }),
      tx({ type: "expense", amount_cents: 3290 }),
      tx({ type: "expense", amount_cents: 1250 }),
      tx({ type: "refund", amount_cents: 1250 }),
      tx({ type: "transfer", amount_cents: 101410 }),
    ], "2026-11-30")
    expect(totals).toEqual({ inCents: 250000, outCents: 3290, plannedCents: 0 })
  })

  it("lançamento desfeito e o estorno dele não contam", () => {
    const totals = monthTotals([
      tx({ type: "expense", amount_cents: 50000, source: "manual", reversed: true }),
      tx({ type: "reversal", amount_cents: 50000, source: "manual", reverses_id: "x" }),
      tx({ type: "expense", amount_cents: 5000, source: "manual" }),
    ], "2026-11-30")
    expect(totals).toEqual({ inCents: 0, outCents: 5000, plannedCents: 0 })
  })

  it("parcela prevista fica à parte", () => {
    const parcela = { source: "manual" as const, installment_plan_id: "p", installment_count: 3 }
    const totals = monthTotals(
      [
        tx({ ...parcela, installment_number: 1, occurred_on: "2026-11-03", amount_cents: 15000 }),
        tx({ ...parcela, installment_number: 2, occurred_on: "2026-11-28", amount_cents: 15000 }),
      ],
      "2026-11-20",
    )
    expect(totals).toEqual({ inCents: 0, outCents: 15000, plannedCents: 15000 })
    expect(isPlanned(tx({ occurred_on: "2026-11-21" }), "2026-11-20")).toBe(true)
    expect(isPlanned(tx({ occurred_on: "2026-11-20" }), "2026-11-20")).toBe(false)
  })
})

describe("groupByDay", () => {
  it("junta os do mesmo dia mantendo a ordem", () => {
    const groups = groupByDay([
      tx({ occurred_on: "2026-11-10" }),
      tx({ occurred_on: "2026-11-10" }),
      tx({ occurred_on: "2026-11-06" }),
    ])
    expect(groups.map((g) => [g.day, g.items.length])).toEqual([
      ["2026-11-10", 2],
      ["2026-11-06", 1],
    ])
  })
})

describe("counterpartOf", () => {
  it("saída: a categoria é o destino e o valor sai negativo da conta", () => {
    expect(counterpartOf(tx({}))).toEqual({ accountId: "comida", statementCents: -1000 })
  })

  it("entrada: a categoria é a origem e o valor entra positivo", () => {
    const t = tx({ type: "income", from_account_id: "salario", to_account_id: "nubank" })
    expect(counterpartOf(t)).toEqual({ accountId: "salario", statementCents: 1000 })
  })

  it("lançado à mão não tem lado trocável", () => {
    expect(counterpartOf(tx({ source: "manual", statement_account_id: null }))).toBeNull()
  })

  it("casado com outro extrato também não: os dois lados são de banco", () => {
    const t = tx({ type: "transfer", from_account_id: "nubank", to_account_id: "cartao", mirror_account_id: "cartao" })
    expect(counterpartOf(t)).toBeNull()
  })
})

describe("isUnclassified", () => {
  const acc = (id: string, system_key: Account["system_key"]): Account => ({
    id,
    name: id,
    kind: "expense",
    is_savings: false,
    icon: null,
    goal_cents: null,
    balance_cents: 0,
    system_key,
  })
  const byId = new Map([
    ["comida", acc("comida", null)],
    ["aclass", acc("aclass", "unclassified_expense")],
  ])

  it("só o que está numa conta do sistema", () => {
    expect(isUnclassified(tx({ to_account_id: "aclass" }), byId)).toBe(true)
    expect(isUnclassified(tx({}), byId)).toBe(false)
  })
})

describe("desfazer", () => {
  const manual = { source: "manual" as const, statement_account_id: null }

  it("o estorno não vira linha; o original continua (riscado)", () => {
    const orig = tx({ ...manual, id: "a", reversed: true })
    const estorno = tx({ ...manual, id: "b", type: "reversal", reverses_id: "a" })
    expect(listed([estorno, orig]).map((t) => t.id)).toEqual(["a"])
  })

  it("só lançamento à mão, ainda não desfeito, pode ser desfeito", () => {
    expect(canUndo(tx(manual))).toBe(true)
    expect(canUndo(tx({ ...manual, reversed: true }))).toBe(false)
    expect(canUndo(tx({ ...manual, type: "reversal", reverses_id: "a" }))).toBe(false)
    expect(canUndo(tx({ source: "import" }))).toBe(false)
  })

  it("parcela já vista na fatura não se desfaz", () => {
    const parcela = { ...manual, installment_plan_id: "p", installment_number: 2, installment_count: 3 }
    expect(canUndo(tx(parcela))).toBe(true)
    expect(canUndo(tx({ ...parcela, mirror_account_id: "cartao" }))).toBe(false)
  })
})
