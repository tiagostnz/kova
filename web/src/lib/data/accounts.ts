// O que as telas que gravam (importar, lançar à mão) precisam: as contas da casa e
// o dia de hoje. Sem casa configurada não dá pra gravar, então vem desligado.

import "server-only"

import { connection } from "next/server"

import { apiGet } from "@/lib/api/client"
import type { Account } from "@/lib/api/types"
import { todayISO } from "@/lib/dates"

export type AccountsPageData =
  | { enabled: false }
  | { enabled: true; today: string; accounts: Account[] }

export async function getAccountsPageData(): Promise<AccountsPageData> {
  await connection()
  const householdId = process.env.KOVA_HOUSEHOLD_ID
  // Sem casa configurada a tela usa dados falsos, e não dá pra gravar em dado falso.
  if (!householdId) return { enabled: false }

  const accounts = await apiGet<Account[]>(`/households/${encodeURIComponent(householdId)}/accounts`)
  return { enabled: true, today: todayISO(), accounts }
}
