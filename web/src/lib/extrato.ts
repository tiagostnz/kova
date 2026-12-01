// Regras do Extrato que não dependem de tela: navegar entre meses, somar o mês,
// agrupar por dia, achar o que ainda está "A classificar" e separar o que é parcela
// prevista. Funções puras, testadas.

import type { Account, Transaction } from "@/lib/api/types"

const MONTH = /^(\d{4})-(0[1-9]|1[0-2])$/

/** "AAAA-MM" do dia de hoje. */
export function monthOf(today: string): string {
  return today.slice(0, 7)
}

/** Lê o ?mes= da URL; valor inválido ou ausente vira o mês de hoje. */
export function parseMonth(value: string | string[] | undefined, today: string): string {
  return typeof value === "string" && MONTH.test(value) ? value : monthOf(today)
}

export function shiftMonth(month: string, delta: number): string {
  const [y, m] = month.split("-").map(Number)
  const total = y * 12 + (m - 1) + delta
  return `${Math.floor(total / 12)}-${String((total % 12) + 1).padStart(2, "0")}`
}

const monthFormat = new Intl.DateTimeFormat("pt-BR", { month: "long", year: "numeric", timeZone: "UTC" })

/** "novembro de 2026" */
export function monthLabel(month: string): string {
  const [y, m] = month.split("-").map(Number)
  return monthFormat.format(new Date(Date.UTC(y, m - 1, 1)))
}

/** Parcela com data depois de hoje: ainda não caiu no cartão. */
export function isPlanned(t: Transaction, today: string): boolean {
  return t.occurred_on > today // AAAA-MM-DD compara como texto
}

/**
 * Quanto entrou e saiu no mês. Transferência entre contas suas (e guardar na
 * caixinha) não é nem entrada nem saída: o dinheiro continua seu.
 * Estorno diminui o que saiu. Lançamento desfeito não conta (nem o estorno dele).
 * Parcela prevista também não: fica à parte, em plannedCents.
 */
export function monthTotals(transactions: Transaction[], today: string) {
  let inCents = 0
  let outCents = 0
  let plannedCents = 0
  for (const t of transactions) {
    if (t.reversed) continue
    if (isPlanned(t, today)) {
      if (t.type === "expense") plannedCents += t.amount_cents
      continue
    }
    if (t.type === "income") inCents += t.amount_cents
    else if (t.type === "expense") outCents += t.amount_cents
    else if (t.type === "refund") outCents -= t.amount_cents
  }
  return { inCents, outCents, plannedCents }
}

/** Agrupa por dia, do mais recente pro mais antigo (a API já manda nessa ordem). */
export function groupByDay(transactions: Transaction[]): { day: string; items: Transaction[] }[] {
  const groups: { day: string; items: Transaction[] }[] = []
  for (const t of transactions) {
    const last = groups[groups.length - 1]
    if (last && last.day === t.occurred_on) last.items.push(t)
    else groups.push({ day: t.occurred_on, items: [t] })
  }
  return groups
}

/**
 * O outro lado de um lançamento importado (a categoria, que dá pra trocar) e o
 * valor do ponto de vista da conta do extrato. Null pra lançamento que não é importado
 * e pro casado com outro extrato (os dois lados vieram de banco).
 */
export function counterpartOf(t: Transaction): { accountId: string; statementCents: number } | null {
  const statement = t.statement_account_id
  if (!statement || t.mirror_account_id || t.type === "other") return null
  if (t.from_account_id === statement) return { accountId: t.to_account_id, statementCents: -t.amount_cents }
  if (t.to_account_id === statement) return { accountId: t.from_account_id, statementCents: t.amount_cents }
  return null
}

/** Importado que ainda está numa conta "A classificar" do sistema. */
export function isUnclassified(t: Transaction, byId: Map<string, Account>): boolean {
  const c = counterpartOf(t)
  return c !== null && byId.get(c.accountId)?.system_key != null
}

/**
 * O que aparece na lista. O estorno não vira linha própria: ele tem a mesma data do
 * original, e o original aparece riscado como "Desfeito".
 */
export function listed(transactions: Transaction[]): Transaction[] {
  return transactions.filter((t) => t.type !== "reversal")
}

/**
 * Lançamento à mão que ainda pode ser desfeito (importado veio do banco; reclassifica).
 * Parcela desfaz a compra toda, e só enquanto a fatura não mostrou a parcela.
 */
export function canUndo(t: Transaction): boolean {
  return (
    t.source === "manual" && !t.reversed && t.reverses_id === null && t.type !== "reversal" && t.mirror_account_id === null
  )
}
