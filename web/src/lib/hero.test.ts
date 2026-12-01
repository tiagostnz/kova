import { describe, expect, it } from "vitest"

import type { Account, UpcomingInstallment } from "@/lib/api/types"
import { relativeDayLabel, todayISO } from "./dates"
import { computeHero, nextPayday } from "./hero"

const account = (over: Partial<Account>): Account => ({
  id: crypto.randomUUID(),
  name: "Conta",
  kind: "asset",
  is_savings: false,
  icon: null,
  goal_cents: null,
  balance_cents: 0,
  system_key: null,
  ...over,
})

describe("nextPayday", () => {
  it("é neste mês quando o dia ainda não chegou", () => {
    expect(nextPayday("2026-11-03", 5)).toBe("2026-11-05")
  })

  it("é no mês seguinte quando já passou", () => {
    expect(nextPayday("2026-11-24", 5)).toBe("2026-12-05")
  })

  it("no próprio dia do pagamento, já conta o próximo", () => {
    expect(nextPayday("2026-11-05", 5)).toBe("2026-12-05")
  })

  it("vira o ano", () => {
    expect(nextPayday("2026-12-20", 5)).toBe("2027-01-05")
  })

  it("dia 31 em mês curto cai no último dia", () => {
    expect(nextPayday("2027-02-10", 31)).toBe("2027-02-28")
    expect(nextPayday("2028-02-10", 31)).toBe("2028-02-29") // bissexto
  })
})

describe("computeHero", () => {
  const contas = [
    account({ name: "Nubank", balance_cents: 189640 }),
    account({ name: "Inter", balance_cents: 32000 }),
    account({ name: "Carteira", balance_cents: 4500 }),
    account({ name: "Viagem", is_savings: true, balance_cents: 120000 }),
    account({ name: "Cartão", kind: "liability", balance_cents: -101410 }),
    account({ name: "Comida", kind: "expense", balance_cents: 80000 }),
  ]

  it("desconta o cartão e ignora caixinhas e categorias", () => {
    const hero = computeHero(contas, 5, "2026-11-21")
    expect(hero.availableCents).toBe(189640 + 32000 + 4500 - 101410) // 124730
    expect(hero.owedOnCardsCents).toBe(101410)
  })

  it("divide pelo número de dias até o pagamento, arredondando pra baixo", () => {
    const hero = computeHero(contas, 5, "2026-11-21")
    expect(hero.nextPayday).toBe("2026-12-05")
    expect(hero.daysLeft).toBe(14)
    expect(hero.perDayCents).toBe(Math.floor(124730 / 14)) // 8909
    expect(hero.status).toBe("ok")
  })

  it("mostra o quanto do ciclo já passou", () => {
    // Ciclo de 05/11 a 05/12 (30 dias); dia 20/11 = 15 dias = metade.
    expect(computeHero(contas, 5, "2026-11-20").cycleProgress).toBeCloseTo(0.5)
  })

  it("fica negativo quando o cartão passa do saldo, sem valor por dia", () => {
    const hero = computeHero(
      [account({ balance_cents: 10000 }), account({ kind: "liability", balance_cents: -25000 })],
      5,
      "2026-11-21",
    )
    expect(hero.status).toBe("negative")
    expect(hero.availableCents).toBe(-15000)
    expect(hero.perDayCents).toBe(0)
  })

  it("sem dia de pagamento, avisa em vez de inventar", () => {
    const hero = computeHero(contas, null, "2026-11-21")
    expect(hero.status).toBe("no_payday")
    expect(hero.nextPayday).toBeNull()
  })

  describe("parcelas previstas", () => {
    const parcela = (occurred_on: string, amount_cents: number): UpcomingInstallment => ({
      transaction_id: crypto.randomUUID(),
      occurred_on,
      description: "Fone",
      installment_number: 2,
      installment_count: 3,
      card_account_id: "cartao",
      amount_cents,
    })
    const previstas = [parcela("2026-12-03", 15000), parcela("2026-12-05", 5000), parcela("2027-01-03", 15000)]

    it("desconta as que caem até o pagamento (inclusive no dia) e guarda o resto como comprometido", () => {
      const hero = computeHero(contas, 5, "2026-11-21", previstas)
      expect(hero.installmentsInCycleCents).toBe(20000)
      expect(hero.committedLaterCents).toBe(15000)
      expect(hero.availableCents).toBe(124730 - 20000)
      expect(hero.perDayCents).toBe(Math.floor((124730 - 20000) / 14))
    })

    it("sem dia de pagamento, nenhuma é descontada: todas são comprometido", () => {
      const hero = computeHero(contas, null, "2026-11-21", previstas)
      expect(hero.availableCents).toBe(124730)
      expect(hero.committedLaterCents).toBe(35000)
    })
  })
})

describe("datas", () => {
  it("hoje é calculado no fuso de Brasília", () => {
    // 02h UTC do dia 25 = 23h do dia 24 em Brasília.
    expect(todayISO(new Date("2026-11-25T02:00:00Z"))).toBe("2026-11-24")
  })

  it("rotula hoje, ontem e o resto", () => {
    expect(relativeDayLabel("2026-11-24", "2026-11-24")).toBe("Hoje")
    expect(relativeDayLabel("2026-11-23", "2026-11-24")).toBe("Ontem")
    expect(relativeDayLabel("2026-11-10", "2026-11-24")).toMatch(/10 de nov/)
  })
})
