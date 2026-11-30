// Monta as opções de "pra onde vai" cada linha do extrato na prévia da importação.
// Função pura (sem React) pra dar pra testar.

import type { Account } from "@/lib/api/types"

/** Valor especial: a linha não entra. Mesmo valor que a API espera nas escolhas. */
export const SKIP = "skip"
/**
 * Valor especial: a linha é o mesmo dinheiro de um lançamento que veio de outro extrato
 * (ex.: pagamento de fatura, na conta e no cartão). Casa com ele em vez de criar outro.
 */
export const SAME = "same"
/** Valor especial: vai pra "A classificar" (a API decide se é de saída ou de entrada). */
export const UNCLASSIFIED = ""

export type OptionGroup = { label: string; options: { value: string; label: string }[] }

/** Contas onde o dinheiro fica e que podem receber um extrato. */
export function importableAccounts(accounts: Account[]): Account[] {
  return accounts.filter((a) => (a.kind === "asset" && !a.is_savings) || a.kind === "liability")
}

/**
 * Grupos de opções pra uma linha. A ordem muda com o sinal: numa saída, "Gastos"
 * vem primeiro; numa entrada, "Entradas". Contas criadas pelo sistema ("A classificar")
 * não aparecem nos grupos: já são a opção padrão.
 */
export function optionGroups(accounts: Account[], importedAccountId: string, amountCents: number): OptionGroup[] {
  const mine = accounts.filter((a) => a.system_key === null && a.id !== importedAccountId)
  const byName = (a: Account, b: Account) => a.name.localeCompare(b.name, "pt-BR")
  const opt = (a: Account) => ({ value: a.id, label: a.name })

  const spending = { label: "Gastos", options: mine.filter((a) => a.kind === "expense").sort(byName).map(opt) }
  const income = { label: "Entradas", options: mine.filter((a) => a.kind === "income").sort(byName).map(opt) }
  const transfer = {
    label: amountCents < 0 ? "Foi pra outra conta sua" : "Veio de outra conta sua",
    options: mine
      .filter((a) => a.kind === "asset" || a.kind === "liability")
      .sort(byName)
      .map((a) => ({ value: a.id, label: a.is_savings ? `Caixinha ${a.name}` : a.name })),
  }

  const groups = amountCents < 0 ? [spending, transfer, income] : [income, transfer, spending]
  return groups.filter((g) => g.options.length > 0)
}
