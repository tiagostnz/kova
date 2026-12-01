"use server"

// Corrigir lançamentos pelo Extrato: trocar a categoria de um importado, ou desfazer
// um feito à mão (ou uma compra parcelada inteira). Roda no servidor do Next e chama a API em Go.

import { revalidatePath } from "next/cache"

import type { ActionResult } from "@/lib/action-result"
import { ApiError, apiPatch, apiPost } from "@/lib/api/client"
import { activeSpaceId } from "@/lib/session"

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

export async function recategorize(transactionId: string, accountId: string): Promise<ActionResult<null>> {
  const householdId = await activeSpaceId()
  if (!householdId) return { ok: false, message: "Reclassificar não funciona com os dados de exemplo." }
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

/**
 * Desfaz um lançamento feito à mão: a API grava o inverso (estorno) e os dois se
 * anulam. Não tem "desfazer o desfazer": errou de novo, lança de novo.
 */
export async function undoEntry(transactionId: string): Promise<ActionResult<null>> {
  const householdId = await activeSpaceId()
  if (!householdId) return { ok: false, message: "Desfazer não funciona com os dados de exemplo." }
  if (!UUID.test(transactionId)) return { ok: false, message: "Lançamento inválido." }

  try {
    await apiPost(`/households/${encodeURIComponent(householdId)}/transactions/${transactionId}/reversal`)
  } catch (err) {
    if (err instanceof ApiError && err.code !== "unreachable" && err.status < 500) {
      return { ok: false, message: err.message }
    }
    console.error("desfazer falhou", err instanceof Error ? err.message : err)
    return { ok: false, message: "Não deu pra desfazer agora. Tente de novo." }
  }

  revalidatePath("/extrato")
  revalidatePath("/")
  return { ok: true, data: null }
}

/**
 * Desfaz uma compra parcelada inteira: as parcelas que já caíram ganham estorno e as
 * previstas são apagadas (ainda não aconteceram). A API recusa se a fatura já mostrou
 * alguma parcela.
 */
export async function undoPurchase(planId: string): Promise<ActionResult<null>> {
  const householdId = await activeSpaceId()
  if (!householdId) return { ok: false, message: "Desfazer não funciona com os dados de exemplo." }
  if (!UUID.test(planId)) return { ok: false, message: "Compra inválida." }

  try {
    await apiPost(`/households/${encodeURIComponent(householdId)}/installment-plans/${planId}/cancel`)
  } catch (err) {
    if (err instanceof ApiError && err.code !== "unreachable" && err.status < 500) {
      return { ok: false, message: err.message }
    }
    console.error("desfazer compra falhou", err instanceof Error ? err.message : err)
    return { ok: false, message: "Não deu pra desfazer agora. Tente de novo." }
  }

  revalidatePath("/extrato")
  revalidatePath("/")
  return { ok: true, data: null }
}
