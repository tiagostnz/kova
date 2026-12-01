"use server"

// Gravar um lançamento feito à mão. Roda no servidor do Next e chama a API em Go,
// que confere de novo se as contas servem pra esse tipo (ledger.Build).
// Gasto no cartão em mais de 1x vira uma compra parcelada (uma parcela por mês).
// Tudo que chega aqui veio do navegador: valida antes de repassar.

import { revalidatePath } from "next/cache"

import type { ActionResult } from "@/lib/action-result"
import { ApiError, apiPost } from "@/lib/api/client"
import { todayISO } from "@/lib/dates"
import { activeSpaceId } from "@/lib/session"
import { ENTRY_KINDS, entrySpec, validateEntry, type EntryKind } from "@/lib/entry-form"
import { MAX_INPUT_CENTS } from "@/lib/money"

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
const MAX_DESCRIPTION = 200 // mesmo limite da API

export type NewEntry = {
  kind: EntryKind
  amountCents: number
  fromId: string
  toId: string
  occurredOn: string
  description: string
  /** Em quantas vezes no cartão; 1 = à vista. */
  installments: number
  /**
   * Gerado quando o formulário abre. Clicar duas vezes em "Salvar" (ou a rede repetir
   * o pedido) manda a mesma chave, e a API não grava duas vezes.
   */
  requestId: string
}

export async function createEntry(input: NewEntry): Promise<ActionResult<null>> {
  const householdId = await activeSpaceId()
  if (!householdId) return { ok: false, message: "Lançar não funciona com os dados de exemplo." }

  if (
    !ENTRY_KINDS.includes(input.kind) ||
    !Number.isSafeInteger(input.amountCents) ||
    input.amountCents <= 0 ||
    input.amountCents > MAX_INPUT_CENTS ||
    !UUID.test(input.fromId) ||
    !UUID.test(input.toId) ||
    !UUID.test(input.requestId) ||
    typeof input.description !== "string"
  ) {
    return { ok: false, message: "Confira os campos e tente de novo." }
  }
  const description = input.description.trim().slice(0, MAX_DESCRIPTION)
  const errors = validateEntry({ ...input, description }, todayISO())
  const first = Object.values(errors)[0]
  if (first) return { ok: false, message: first }

  const base = `/households/${encodeURIComponent(householdId)}`
  const idempotency_key = `manual:${input.requestId}`
  try {
    if (input.installments > 1) {
      // A API confere que a origem é cartão e o destino é categoria de gasto.
      await apiPost(`${base}/installment-plans`, {
        description,
        total_cents: input.amountCents,
        installments: input.installments,
        purchased_on: input.occurredOn,
        card_account_id: input.fromId,
        expense_account_id: input.toId,
        idempotency_key,
      })
    } else {
      await apiPost(`${base}/transactions`, {
        // O tipo vem da aba ("guardei" é transferência), não do navegador.
        type: entrySpec(input.kind, []).type,
        amount_cents: input.amountCents,
        from_account_id: input.fromId,
        to_account_id: input.toId,
        occurred_on: input.occurredOn,
        description,
        idempotency_key,
      })
    }
    revalidatePath("/")
    revalidatePath("/extrato")
    return { ok: true, data: null }
  } catch (err) {
    // Mesma chave de antes: o primeiro pedido já gravou (clique duplo, rede repetindo).
    if (err instanceof ApiError && err.status === 409 && err.code === "duplicate") return { ok: true, data: null }
    if (err instanceof ApiError && err.code !== "unreachable" && err.status < 500) {
      return { ok: false, message: err.message }
    }
    console.error("lançar falhou", err instanceof Error ? err.message : err)
    return { ok: false, message: "Não deu pra salvar agora. Tente de novo." }
  }
}
