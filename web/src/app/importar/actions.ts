"use server"

// Server Actions da importação. Rodam no servidor do Next e repassam o arquivo
// pra API em Go (o navegador nunca fala com a API direto, igual à tela inicial).
// Tudo que chega aqui veio do navegador: valida antes de repassar.

import { revalidatePath } from "next/cache"

import type { ActionResult } from "@/lib/action-result"
import { ApiError, apiPostForm } from "@/lib/api/client"
import { activeSpaceId } from "@/lib/session"
import type { ImportPreview, ImportResult } from "@/lib/api/types"

const MAX_FILE_BYTES = 2 * 1024 * 1024
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

/** Lê e confere o que veio do formulário; devolve o FormData pronto pra API. */
function toApiForm(form: FormData): FormData | string {
  const accountId = form.get("account_id")
  const file = form.get("file")
  if (typeof accountId !== "string" || !UUID.test(accountId)) return "Escolha de qual conta é o extrato."
  if (!(file instanceof File) || file.size === 0) return "Escolha o arquivo do extrato."
  if (file.size > MAX_FILE_BYTES) return "Arquivo grande demais (máximo 2 MB)."

  const out = new FormData()
  out.set("account_id", accountId)
  out.set("file", file, file.name)
  const choices = form.get("choices")
  if (typeof choices === "string") out.set("choices", choices)
  return out
}

async function householdPath(): Promise<string | null> {
  const id = await activeSpaceId()
  return id ? `/households/${encodeURIComponent(id)}` : null
}

function failure(err: unknown): { ok: false; message: string } {
  if (err instanceof ApiError) {
    // As mensagens da API já são escritas pra pessoa ("esse arquivo é a fatura do cartão...").
    if (err.code === "unreachable") return { ok: false, message: "Não deu pra falar com o servidor. Tente de novo." }
    if (err.status < 500) return { ok: false, message: err.message }
  }
  console.error("importação falhou", err instanceof Error ? err.message : err)
  return { ok: false, message: "Algo deu errado do nosso lado. Seus dados não foram alterados." }
}

export async function previewImport(form: FormData): Promise<ActionResult<ImportPreview>> {
  const base = await householdPath()
  if (!base) return { ok: false, message: "Importar não funciona com os dados de exemplo." }
  const body = toApiForm(form)
  if (typeof body === "string") return { ok: false, message: body }
  try {
    return { ok: true, data: await apiPostForm<ImportPreview>(`${base}/imports/preview`, body) }
  } catch (err) {
    return failure(err)
  }
}

export async function confirmImport(form: FormData): Promise<ActionResult<ImportResult>> {
  const base = await householdPath()
  if (!base) return { ok: false, message: "Importar não funciona com os dados de exemplo." }
  const body = toApiForm(form)
  if (typeof body === "string") return { ok: false, message: body }
  try {
    const data = await apiPostForm<ImportResult>(`${base}/imports`, body)
    // Saldo e últimos lançamentos mudaram: a tela inicial busca de novo.
    revalidatePath("/")
    return { ok: true, data }
  } catch (err) {
    return failure(err)
  }
}
