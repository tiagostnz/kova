// O que o Extrato precisa: as contas da casa e os lançamentos de um mês.

import "server-only"

import { connection } from "next/server"

import { apiGet } from "@/lib/api/client"
import type { Account, Transaction } from "@/lib/api/types"
import { todayISO } from "@/lib/dates"
import { parseMonth } from "@/lib/extrato"
import { mockAccounts, mockTransactions } from "./mock"

export type ExtratoData = {
  /** "mock" = dados falsos (sem KOVA_HOUSEHOLD_ID): dá pra ver, não dá pra reclassificar. */
  mode: "api" | "mock"
  today: string
  month: string // AAAA-MM
  accounts: Account[]
  transactions: Transaction[]
}

export async function getExtratoData(mes: string | string[] | undefined): Promise<ExtratoData> {
  await connection()
  const today = todayISO()
  const month = parseMonth(mes, today)

  const householdId = process.env.KOVA_HOUSEHOLD_ID
  if (!householdId) {
    const transactions = mockTransactions(today).filter((t) => t.occurred_on.startsWith(month))
    return { mode: "mock", today, month, accounts: mockAccounts, transactions }
  }

  const base = `/households/${encodeURIComponent(householdId)}`
  const [accounts, transactions] = await Promise.all([
    apiGet<Account[]>(`${base}/accounts`),
    apiGet<Transaction[]>(`${base}/transactions?month=${month}`),
  ])
  return { mode: "api", today, month, accounts, transactions }
}
