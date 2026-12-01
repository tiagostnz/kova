// O herói da tela inicial: "quanto ainda posso gastar até o próximo pagamento".
//
// docs/modelo-de-dados.md:
//   disponível = dinheiro do dia a dia (contas "asset" que não são caixinha)
//              − o que se deve nos cartões (contas "liability")
//              − parcelas previstas que caem até o próximo pagamento
// As parcelas dos meses seguintes não entram na conta: aparecem à parte, como
// "comprometido". Contas fixas e o planejado pras caixinhas entram depois.

import type { Account, UpcomingInstallment } from "@/lib/api/types"
import { daysBetween, daysInMonth, parseISO, toISO } from "@/lib/dates"

export type HeroStatus = "ok" | "negative" | "no_payday"

export type Hero = {
  status: HeroStatus
  availableCents: number
  perDayCents: number
  daysLeft: number
  nextPayday: string | null // AAAA-MM-DD
  /** 0..1: quanto do ciclo entre pagamentos já passou (pra barra). */
  cycleProgress: number
  owedOnCardsCents: number
  /** Parcelas que ainda vão cair no cartão até o próximo pagamento (já descontadas). */
  installmentsInCycleCents: number
  /** Parcelas depois do próximo pagamento: não descontadas, só mostradas. */
  committedLaterCents: number
}

/** O dia do pagamento naquele mês; se o mês for curto (dia 31 em fevereiro), cai no último dia. */
function paydayIn(y: number, m: number, payDay: number): string {
  return toISO({ y, m, d: Math.min(payDay, daysInMonth(y, m)) })
}

function shiftMonth(y: number, m: number, delta: number): { y: number; m: number } {
  const total = y * 12 + (m - 1) + delta
  return { y: Math.floor(total / 12), m: (total % 12) + 1 }
}

/**
 * Próximo pagamento a partir de hoje. No próprio dia do pagamento, o próximo
 * já é o do mês seguinte (o de hoje "já caiu").
 */
export function nextPayday(today: string, payDay: number): string {
  const { y, m } = parseISO(today)
  const thisMonth = paydayIn(y, m, payDay)
  if (daysBetween(today, thisMonth) > 0) return thisMonth
  const next = shiftMonth(y, m, 1)
  return paydayIn(next.y, next.m, payDay)
}

/** O pagamento anterior ao próximo: início do ciclo atual. */
export function previousPayday(next: string, payDay: number): string {
  const { y, m } = parseISO(next)
  const prev = shiftMonth(y, m, -1)
  return paydayIn(prev.y, prev.m, payDay)
}

/**
 * @param upcoming parcelas previstas (data depois de hoje), da API.
 */
export function computeHero(
  accounts: Account[],
  payDay: number | null,
  today: string,
  upcoming: UpcomingInstallment[] = [],
): Hero {
  const spendable = accounts
    .filter((a) => a.kind === "asset" && !a.is_savings)
    .reduce((sum, a) => sum + a.balance_cents, 0)

  // No ledger, dívida de cartão tem saldo negativo (crédito). Devo = −saldo.
  const owed = accounts
    .filter((a) => a.kind === "liability")
    .reduce((sum, a) => sum - a.balance_cents, 0)

  const allUpcoming = upcoming.reduce((sum, i) => sum + i.amount_cents, 0)

  if (payDay === null) {
    // Sem dia do pagamento não tem ciclo: nada é "até o pagamento", tudo é comprometido.
    return {
      status: "no_payday",
      availableCents: spendable - Math.max(owed, 0),
      perDayCents: 0,
      daysLeft: 0,
      nextPayday: null,
      cycleProgress: 0,
      owedOnCardsCents: Math.max(owed, 0),
      installmentsInCycleCents: 0,
      committedLaterCents: allUpcoming,
    }
  }

  const next = nextPayday(today, payDay)
  const prev = previousPayday(next, payDay)
  const daysLeft = daysBetween(today, next) // sempre ≥ 1
  const cycleLength = daysBetween(prev, next)

  // Parcela que cai até o dia do pagamento já pesa neste ciclo. Datas AAAA-MM-DD
  // comparam como texto.
  const inCycle = upcoming.filter((i) => i.occurred_on <= next).reduce((sum, i) => sum + i.amount_cents, 0)
  const available = spendable - Math.max(owed, 0) - inCycle

  return {
    status: available < 0 ? "negative" : "ok",
    availableCents: available,
    // Arredonda pra baixo: melhor sobrar um centavo do que prometer o que não tem.
    perDayCents: available > 0 ? Math.floor(available / daysLeft) : 0,
    daysLeft,
    nextPayday: next,
    cycleProgress: Math.min(1, Math.max(0, daysBetween(prev, today) / cycleLength)),
    owedOnCardsCents: Math.max(owed, 0),
    installmentsInCycleCents: inCycle,
    committedLaterCents: allUpcoming - inCycle,
  }
}
