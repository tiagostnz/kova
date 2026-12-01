// Regras do "Lançar à mão", sem tela: o que cada aba grava e quais contas aparecem em
// cada ponta. Função pura, testada. Quem confere de verdade é a API (ledger.Build).

import type { Account } from "@/lib/api/types"

export type EntryKind = "saiu" | "entrou" | "guardei" | "transferi"

export const ENTRY_KINDS: EntryKind[] = ["saiu", "entrou", "guardei", "transferi"]

/** Lê o ?tipo= da URL; valor inválido vira "saiu" (o mais comum no dia a dia). */
export function parseKind(value: string | string[] | undefined): EntryKind {
  return typeof value === "string" && (ENTRY_KINDS as string[]).includes(value) ? (value as EntryKind) : "saiu"
}

export type Side = { label: string; options: { value: string; label: string }[] }

export type EntrySpec = {
  /** Tipo que a API entende. "Guardei" é uma transferência pra caixinha. */
  type: "income" | "expense" | "transfer"
  tab: string
  from: Side
  to: Side
  /** O que falta cadastrar quando uma das pontas fica sem opção. */
  missing: string | null
}

const byName = (a: Account, b: Account) => a.name.localeCompare(b.name, "pt-BR")
const label = (a: Account) =>
  a.is_savings ? `Caixinha ${a.name}` : a.kind === "liability" ? `${a.name} (cartão)` : a.name

/** Cada grupo em ordem alfabética, na ordem dada: conta antes de cartão (a primeira é o padrão). */
function side(text: string, ...groups: Account[][]): Side {
  return { label: text, options: groups.flatMap((g) => [...g].sort(byName)).map((a) => ({ value: a.id, label: label(a) })) }
}

export function entrySpec(kind: EntryKind, all: Account[]): EntrySpec {
  // Contas do sistema ("A classificar") são pra importação: à mão a pessoa escolhe.
  const mine = all.filter((a) => a.system_key === null)
  const money = mine.filter((a) => a.kind === "asset" && !a.is_savings)
  const cards = mine.filter((a) => a.kind === "liability")
  const savings = mine.filter((a) => a.kind === "asset" && a.is_savings)
  const expense = mine.filter((a) => a.kind === "expense")
  const income = mine.filter((a) => a.kind === "income")

  let spec: Omit<EntrySpec, "missing">
  switch (kind) {
    case "saiu":
      spec = { type: "expense", tab: "Saiu", from: side("Saiu de onde", money, cards), to: side("Com o quê", expense) }
      break
    case "entrou":
      // Pode cair direto numa caixinha (ex.: rendimento).
      spec = { type: "income", tab: "Entrou", from: side("Veio de", income), to: side("Caiu em", money, savings) }
      break
    case "guardei":
      spec = { type: "transfer", tab: "Guardei", from: side("Saiu de", money), to: side("Pra caixinha", savings) }
      break
    case "transferi":
      // Entre contas suas: Pix pro outro banco, pagar a fatura, tirar da caixinha.
      spec = {
        type: "transfer",
        tab: "Transferi",
        from: side("De", money, savings),
        to: side("Pra", money, savings, cards),
      }
      break
  }

  const missing =
    spec.from.options.length === 0 || spec.to.options.length === 0 || (kind === "transferi" && money.length + savings.length < 2)
      ? missingText(kind)
      : null
  return { ...spec, missing }
}

function missingText(kind: EntryKind): string {
  switch (kind) {
    case "saiu":
      return "Pra lançar um gasto, cadastre uma conta (ou cartão) e uma categoria de gasto."
    case "entrou":
      return "Pra lançar uma entrada, cadastre uma conta e uma categoria de entrada (ex.: Salário)."
    case "guardei":
      return "Pra guardar, cadastre uma caixinha."
    case "transferi":
      return "Pra transferir, você precisa de pelo menos duas contas."
  }
}

/** Gasto no cartão pode ser parcelado; no débito, no Pix ou no dinheiro, não. */
export function canSplit(kind: EntryKind, fromId: string, accounts: Account[]): boolean {
  return kind === "saiu" && accounts.some((a) => a.id === fromId && a.kind === "liability")
}

/** Até quantas vezes a tela deixa parcelar (a API aceita até 48). */
export const MAX_INSTALLMENTS = 24

export type EntryInput = {
  kind: EntryKind
  amountCents: number | null
  fromId: string
  toId: string
  occurredOn: string
  description: string
  /** Em quantas vezes no cartão; 1 = à vista. */
  installments: number
}

export type EntryField = "amount" | "from" | "to" | "date" | "installments"

/** Erros por campo, já no texto da tela. Vazio = pode mandar. */
export function validateEntry(input: EntryInput, today: string): Partial<Record<EntryField, string>> {
  const errors: Partial<Record<EntryField, string>> = {}
  const n = input.installments
  if (!Number.isInteger(n) || n < 1 || n > MAX_INSTALLMENTS) errors.installments = "Escolha em quantas vezes."
  else if (n > 1 && input.kind !== "saiu") errors.installments = "Só gasto no cartão é parcelado."

  if (input.amountCents === null) errors.amount = "Digite um valor, tipo 30 ou 12,50."
  else if (n > 1 && input.amountCents < n) errors.amount = `Valor pequeno demais pra dividir em ${n}x.`
  if (!input.fromId) errors.from = "Escolha de onde."
  if (!input.toId) errors.to = "Escolha pra onde."
  else if (input.fromId === input.toId) errors.to = "Origem e destino precisam ser diferentes."
  if (!/^\d{4}-\d{2}-\d{2}$/.test(input.occurredOn)) errors.date = "Escolha a data."
  // Futuro é "previsto": só as próximas parcelas de uma compra (que já aconteceu).
  else if (input.occurredOn > today) errors.date = "A data não pode ser depois de hoje."
  return errors
}
