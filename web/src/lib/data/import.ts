// O que a tela de importar precisa: as contas da casa, pra escolher de qual conta
// é o extrato e qual categoria vai em cada linha.

import "server-only"

import { connection } from "next/server"

import { apiGet } from "@/lib/api/client"
import type { Account } from "@/lib/api/types"
import { todayISO } from "@/lib/dates"

export type ImportPageData =
  | { enabled: false }
  | { enabled: true; today: string; accounts: Account[] }

export async function getImportPageData(): Promise<ImportPageData> {
  await connection()
  const householdId = process.env.KOVA_HOUSEHOLD_ID
  // Sem casa configurada a tela usa dados falsos, e não dá pra importar em dado falso.
  if (!householdId) return { enabled: false }

  const accounts = await apiGet<Account[]>(`/households/${encodeURIComponent(householdId)}/accounts`)
  return { enabled: true, today: todayISO(), accounts }
}
