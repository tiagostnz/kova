import { describe, expect, it } from "vitest"

import type { Account } from "@/lib/api/types"

import { canSplit, entrySpec, parseKind, validateEntry, type EntryInput } from "./entry-form"

const acc = (id: string, kind: Account["kind"], extra: Partial<Account> = {}): Account => ({
  id,
  name: id,
  kind,
  is_savings: false,
  icon: null,
  goal_cents: null,
  balance_cents: 0,
  system_key: null,
  ...extra,
})

const accounts: Account[] = [
  acc("Nubank", "asset"),
  acc("Inter", "asset"),
  acc("Viagem", "asset", { is_savings: true }),
  acc("Cartão", "liability"),
  acc("Comida", "expense"),
  acc("A classificar", "expense", { system_key: "unclassified_expense" }),
  acc("Salário", "income"),
  acc("Patrimônio", "equity"),
]

const ids = (s: { options: { value: string }[] }) => s.options.map((o) => o.value)

describe("entrySpec", () => {
  it("saiu: de conta (primeiro) ou cartão, pra categoria de gasto (sem A classificar)", () => {
    const s = entrySpec("saiu", accounts)
    expect(s.type).toBe("expense")
    expect(ids(s.from)).toEqual(["Inter", "Nubank", "Cartão"])
    expect(ids(s.to)).toEqual(["Comida"])
    expect(s.from.options[2].label).toBe("Cartão (cartão)")
    expect(s.missing).toBeNull()
  })

  it("entrou: de categoria de entrada, pra conta ou caixinha", () => {
    const s = entrySpec("entrou", accounts)
    expect(s.type).toBe("income")
    expect(ids(s.from)).toEqual(["Salário"])
    expect(ids(s.to)).toEqual(["Inter", "Nubank", "Viagem"])
    expect(s.to.options.find((o) => o.value === "Viagem")?.label).toBe("Caixinha Viagem")
  })

  it("guardei: transferência de conta pra caixinha", () => {
    const s = entrySpec("guardei", accounts)
    expect(s.type).toBe("transfer")
    expect(ids(s.from)).toEqual(["Inter", "Nubank"])
    expect(ids(s.to)).toEqual(["Viagem"])
  })

  it("transferi: entre contas suas, inclusive pagar o cartão e tirar da caixinha", () => {
    const s = entrySpec("transferi", accounts)
    expect(ids(s.from)).toEqual(["Inter", "Nubank", "Viagem"])
    expect(ids(s.to)).toEqual(["Inter", "Nubank", "Viagem", "Cartão"])
  })

  it("diz o que falta cadastrar", () => {
    expect(entrySpec("guardei", [acc("Nubank", "asset")]).missing).toMatch(/caixinha/)
    expect(entrySpec("transferi", [acc("Nubank", "asset"), acc("Cartão", "liability")]).missing).toMatch(/duas contas/)
    expect(entrySpec("saiu", [acc("Nubank", "asset")]).missing).toMatch(/categoria de gasto/)
  })
})

describe("parseKind", () => {
  it("cai em saiu quando o ?tipo= é inválido", () => {
    expect(parseKind("guardei")).toBe("guardei")
    expect(parseKind("hack")).toBe("saiu")
    expect(parseKind(undefined)).toBe("saiu")
    expect(parseKind(["entrou"])).toBe("saiu")
  })
})

describe("validateEntry", () => {
  const ok: EntryInput = {
    kind: "saiu",
    amountCents: 3000,
    fromId: "Nubank",
    toId: "Comida",
    occurredOn: "2026-11-30",
    description: "",
    installments: 1,
  }

  it("passa quando está tudo certo", () => {
    expect(validateEntry(ok, "2026-11-30")).toEqual({})
  })

  it("explica cada campo errado", () => {
    expect(validateEntry({ ...ok, amountCents: null }, "2026-11-30").amount).toMatch(/valor/)
    expect(validateEntry({ ...ok, fromId: "" }, "2026-11-30").from).toBeDefined()
    expect(validateEntry({ ...ok, toId: "Nubank" }, "2026-11-30").to).toMatch(/diferentes/)
    expect(validateEntry({ ...ok, occurredOn: "2026-12-01" }, "2026-11-30").date).toMatch(/depois de hoje/)
  })

  it("parcelado: só gasto, de 1x a 24x, com pelo menos 1 centavo por parcela", () => {
    expect(validateEntry({ ...ok, installments: 12 }, "2026-11-30")).toEqual({})
    expect(validateEntry({ ...ok, installments: 0 }, "2026-11-30").installments).toBeDefined()
    expect(validateEntry({ ...ok, installments: 25 }, "2026-11-30").installments).toBeDefined()
    expect(validateEntry({ ...ok, installments: 2.5 }, "2026-11-30").installments).toBeDefined()
    expect(validateEntry({ ...ok, kind: "entrou", installments: 3 }, "2026-11-30").installments).toMatch(/cartão/)
    expect(validateEntry({ ...ok, amountCents: 2, installments: 3 }, "2026-11-30").amount).toMatch(/3x/)
  })
})

describe("canSplit", () => {
  it("só gasto que sai do cartão", () => {
    expect(canSplit("saiu", "Cartão", accounts)).toBe(true)
    expect(canSplit("saiu", "Nubank", accounts)).toBe(false)
    expect(canSplit("transferi", "Cartão", accounts)).toBe(false)
  })
})
