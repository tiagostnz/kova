// Dados falsos no MESMO formato da API em Go. Usados quando não há casa configurada
// (sem KOVA_HOUSEHOLD_ID): dá pra mexer no visual sem subir banco nem API.
// As datas são relativas a hoje, pra tela sempre parecer "viva".

import type { Account, Household, Transaction, UpcomingInstallment } from "@/lib/api/types"
import { addDays } from "@/lib/dates"
import type { AccountIconKey } from "@/lib/icons"

export const mockHousehold: Household = { id: "casa-demo", name: "Casa do Tiago", pay_day: 5 }

const acc = (id: string, icon: AccountIconKey, over: Partial<Account>): Account => ({
  id,
  name: id,
  kind: "asset",
  is_savings: false,
  icon,
  goal_cents: null,
  balance_cents: 0,
  system_key: null,
  ...over,
})

export const mockAccounts: Account[] = [
  // Dinheiro do dia a dia
  acc("nubank", "bank", { name: "Nubank", balance_cents: 189640 }),
  acc("inter", "bank", { name: "Inter", balance_cents: 32000 }),
  acc("carteira", "wallet", { name: "Carteira", balance_cents: 4500 }),
  // Cartão (dívida = saldo negativo)
  acc("cartao", "card", { name: "Cartão Nubank", kind: "liability", balance_cents: -101410 }),
  // Caixinhas
  acc("viagem", "plane", { name: "Viagem", is_savings: true, goal_cents: 300000, balance_cents: 120000 }),
  acc("reserva", "shield", { name: "Reserva", is_savings: true, goal_cents: 500000, balance_cents: 80000 }),
  acc("show", "ticket", { name: "Show", is_savings: true, goal_cents: 40000, balance_cents: 31000 }),
  // Categorias
  acc("salario", "briefcase", { name: "Salário", kind: "income", balance_cents: -250000 }),
  acc("freela", "laptop", { name: "Freela", kind: "income", balance_cents: -40000 }),
  acc("comida", "food", { name: "Comida", kind: "expense", balance_cents: 68390 }),
  acc("transporte", "bus", { name: "Transporte", kind: "expense", balance_cents: 21250 }),
  acc("assinaturas", "tv", { name: "Assinaturas", kind: "expense", balance_cents: 8970 }),
  acc("lazer", "game", { name: "Lazer", kind: "expense", balance_cents: 15400 }),
]

export function mockTransactions(today: string): Transaction[] {
  let n = 0
  const tx = (
    daysAgo: number,
    type: Transaction["type"],
    amount: number,
    from: string,
    to: string,
    description: string,
  ): Transaction => ({
    id: `tx-${++n}`,
    occurred_on: addDays(today, -daysAgo),
    description,
    type,
    amount_cents: amount,
    from_account_id: from,
    to_account_id: to,
    to_savings: mockAccounts.find((a) => a.id === to)?.is_savings ?? false,
    source: "demo",
    statement_account_id: null,
    mirror_account_id: null,
    reverses_id: null,
    reversed: false,
    installment_plan_id: null,
    installment_number: null,
    installment_count: null,
  })

  return [
    tx(0, "expense", 3290, "nubank", "comida", "Almoço"),
    tx(0, "expense", 880, "cartao", "transporte", "Uber"),
    tx(1, "transfer", 10000, "nubank", "viagem", ""),
    tx(1, "expense", 2190, "cartao", "assinaturas", "Spotify"),
    tx(2, "income", 40000, "freela", "nubank", "Site da padaria"),
    tx(3, "expense", 5490, "cartao", "lazer", "Cinema"),
    tx(4, "expense", 12750, "nubank", "comida", "Mercado"),
  ]
}

/** Um fone em 3x no cartão: duas parcelas ainda por vir. */
export function mockUpcoming(today: string): UpcomingInstallment[] {
  const parcela = (n: number, daysAhead: number): UpcomingInstallment => ({
    transaction_id: `parcela-${n}`,
    occurred_on: addDays(today, daysAhead),
    description: "Fone",
    installment_number: n,
    installment_count: 3,
    card_account_id: "cartao",
    amount_cents: 15000,
  })
  return [parcela(2, 9), parcela(3, 39)]
}
