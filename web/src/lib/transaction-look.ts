// Como cada lançamento aparece na tela, do jeito da pessoa ("Entrou", "Saiu"...).
// Usado na tela inicial e no Extrato.

import {
  ArrowDownLeft,
  ArrowLeftRight,
  ArrowUpRight,
  PiggyBank,
  SlidersHorizontal,
  Undo2,
  Wallet,
  type LucideIcon,
} from "lucide-react"

import type { Account, Transaction } from "@/lib/api/types"

export type Look = { verb: string; icon: LucideIcon; sign: 1 | -1 | 0 }

/**
 * Nunca depende só de cor (daltonismo): sempre tem ícone + palavra + sinal no valor.
 */
export function lookOf(t: Transaction): Look {
  if (t.type === "income") return { verb: "Entrou", icon: ArrowDownLeft, sign: 1 }
  if (t.type === "expense") return { verb: "Saiu", icon: ArrowUpRight, sign: -1 }
  // Estorno: o dinheiro de um gasto voltou (ex.: compra cancelada no cartão).
  if (t.type === "refund") return { verb: "Voltou", icon: Undo2, sign: 1 }
  if (t.type === "opening") return { verb: "Saldo inicial", icon: Wallet, sign: 0 }
  // Estorno de lançamento à mão: não vira linha (lib/extrato.ts listed), mas tem nome.
  if (t.type === "reversal") return { verb: "Desfeito", icon: Undo2, sign: 0 }
  if (t.type === "other") return { verb: "Ajuste", icon: SlidersHorizontal, sign: 0 }
  if (t.to_savings) return { verb: "Guardou", icon: PiggyBank, sign: 0 }
  return { verb: "Transferiu", icon: ArrowLeftRight, sign: 0 }
}

/** Entrada e estorno vêm DE uma categoria; o resto vai PRA uma. */
export const comesIn = (t: Transaction) => t.type === "income" || t.type === "refund"

/** Título, ícone e conta de um lançamento, já resolvidos pelas contas da casa. */
export function describe(t: Transaction, byId: Map<string, Account>) {
  const look = lookOf(t)
  const from = byId.get(t.from_account_id)
  const to = byId.get(t.to_account_id)
  if (t.type === "opening") {
    // O outro lado é o patrimônio (a pessoa nunca vê). Dinheiro que já tinha entra
    // positivo; dívida que já existia (cartão) aparece negativa.
    const fromEquity = from?.kind === "equity"
    const account = fromEquity ? to : from
    const cents = fromEquity ? t.amount_cents : -t.amount_cents
    // Título é a conta ("Nubank"); a linha de baixo já diz "Saldo inicial".
    return { look, category: account, title: account?.name ?? "Saldo inicial", where: undefined, cents }
  }
  // A "categoria" que dá o ícone: de onde veio (entrada) ou pra onde foi (saída/caixinha).
  const category = comesIn(t) ? from : to
  const title = t.description || (look.verb === "Guardou" ? `Caixinha ${to?.name ?? ""}` : (category?.name ?? ""))
  const where = comesIn(t) ? to?.name : from?.name
  // Valor com o sinal do ponto de vista da pessoa: saída negativa, entrada positiva.
  const cents = look.sign === -1 ? -t.amount_cents : t.amount_cents
  return { look, category, title, where, cents }
}
