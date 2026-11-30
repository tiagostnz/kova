"use server"

// Trocar a categoria de um lançamento importado. Roda no servidor do Next e chama
// a API em Go (que recusa lançamento manual: esse se corrige com estorno).

import { revalidatePath } from "next/cache"

import type { ActionResult } from "@/lib/action-result"
import { ApiError, apiPatch } from "@/lib/api/client"

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

export async function recategorize(transactionId: string, accountId: string): Promise<ActionResult<null>> {
  const householdId = process.env.KOVA_HOUSEHOLD_ID
  if (!householdId) return { ok: false, message: "Reclassificar precisa da API ligada (KOVA_HOUSEHOLD_ID)." }
  if (!UUID.test(transactionId) || !UUID.test(accountId)) return { ok: false, message: "Categoria inválida." }

  try {
    await apiPatch(`/households/${encodeURIComponent(householdId)}/transactions/${transactionId}`, {
      counterpart_account_id: accountId,
    })
  } catch (err) {
    if (err instanceof ApiError && err.code !== "unreachable" && err.status < 500) {
      return { ok: false, message: err.message }
    }
    console.error("reclassificar falhou", err instanceof Error ? err.message : err)
    return { ok: false, message: "Não deu pra salvar agora. Tente de novo." }
  }

  // Muda o total do mês e, se for transferência pro cartão, o saldo da tela inicial.
  revalidatePath("/extrato")
  revalidatePath("/")
  return { ok: true, data: null }
}
