// O que o Extrato precisa: as contas do espaço aberto e os lançamentos de um mês.

import "server-only"

import { connection } from "next/server"

import { apiGet } from "@/lib/api/client"
import type { Account, Transaction } from "@/lib/api/types"
import { todayISO } from "@/lib/dates"
import { parseMonth } from "@/lib/extrato"
import { isMockMode, requireViewer } from "@/lib/session"
import { mockAccounts, mockTransactions } from "./mock"

export type ExtratoData = {
  /** "mock" = dados falsos (KOVA_MOCK=1): dá pra ver, não dá pra reclassificar. */
  mode: "api" | "mock"
  /** Pode corrigir (reclassificar, desfazer)? Não em dado falso nem pra quem só visualiza. */
  canWrite: boolean
  today: string
  month: string // AAAA-MM
  accounts: Account[]
  transactions: Transaction[]
}

export async function getExtratoData(mes: string | string[] | undefined): Promise<ExtratoData> {
  await connection()
  const today = todayISO()
  const month = parseMonth(mes, today)

  if (isMockMode()) {
    const transactions = mockTransactions(today).filter((t) => t.occurred_on.startsWith(month))
    return { mode: "mock", canWrite: false, today, month, accounts: mockAccounts, transactions }
  }

  const { space } = await requireViewer()
  const base = `/households/${encodeURIComponent(space.id)}`
  const [accounts, transactions] = await Promise.all([
    apiGet<Account[]>(`${base}/accounts`),
    apiGet<Transaction[]>(`${base}/transactions?month=${month}`),
  ])
  return { mode: "api", canWrite: space.role !== "viewer", today, month, accounts, transactions }
}
