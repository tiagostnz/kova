// O que as telas que gravam (importar, lançar à mão) precisam: as contas do espaço
// aberto e o dia de hoje. Em dado falso, ou pra quem só visualiza, vem desligado.

import "server-only"

import { connection } from "next/server"

import { apiGet } from "@/lib/api/client"
import type { Account } from "@/lib/api/types"
import { todayISO } from "@/lib/dates"
import { isMockMode, requireViewer } from "@/lib/session"

export type AccountsPageData =
  | { enabled: false; reason: "mock" | "viewer" }
  | { enabled: true; today: string; accounts: Account[] }

export async function getAccountsPageData(): Promise<AccountsPageData> {
  await connection()
  // Em dado falso não dá pra gravar.
  if (isMockMode()) return { enabled: false, reason: "mock" }
  const { space } = await requireViewer()
  if (space.role === "viewer") return { enabled: false, reason: "viewer" }

  const accounts = await apiGet<Account[]>(`/households/${encodeURIComponent(space.id)}/accounts`)
  return { enabled: true, today: todayISO(), accounts }
}
