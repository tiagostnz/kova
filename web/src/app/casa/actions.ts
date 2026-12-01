"use server"

// Espaços: trocar entre o pessoal e a Casa, criar Casa, convidar, aceitar convite,
// dia do pagamento e sair. Tudo passa pela API, que confere se a pessoa pode.

import { revalidatePath } from "next/cache"
import { cookies } from "next/headers"
import { redirect } from "next/navigation"

import { signOut } from "@/auth"
import type { ActionResult } from "@/lib/action-result"
import { ApiError, apiPatch, apiPost } from "@/lib/api/client"
import type { Invite, InvitePreview, Space } from "@/lib/api/types"
import { SPACE_COOKIE, requireViewer } from "@/lib/session"

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
// O código do convite: 32 bytes em base64url = 43 caracteres.
const TOKEN = /^[A-Za-z0-9_-]{20,100}$/

async function openSpace(id: string) {
  ;(await cookies()).set(SPACE_COOKIE, id, {
    httpOnly: true,
    sameSite: "lax",
    secure: process.env.NODE_ENV === "production",
    path: "/",
    maxAge: 60 * 60 * 24 * 365,
  })
  revalidatePath("/", "layout")
}

function failure(err: unknown, what: string): { ok: false; message: string } {
  if (err instanceof ApiError && err.code !== "unreachable" && err.status < 500) return { ok: false, message: err.message }
  console.error(`${what} falhou`, err instanceof Error ? err.message : err)
  return { ok: false, message: "Não deu agora. Tente de novo." }
}

/** Abre outro espaço. Só um dos espaços da própria pessoa. */
export async function switchSpace(id: string): Promise<void> {
  const viewer = await requireViewer()
  if (!viewer.spaces.some((s) => s.id === id)) return
  await openSpace(id)
}

export async function createCasa(input: { name: string; payDay: number | null }): Promise<ActionResult<null>> {
  const name = String(input.name ?? "").trim()
  if (!name || name.length > 60) return { ok: false, message: "Dê um nome pra Casa (até 60 letras)." }
  const payDay = input.payDay
  if (payDay !== null && (!Number.isInteger(payDay) || payDay < 1 || payDay > 31)) {
    return { ok: false, message: "O dia do pagamento vai de 1 a 31." }
  }
  let space: Space
  try {
    space = await apiPost<Space>("/households", { name, pay_day: payDay })
  } catch (err) {
    return failure(err, "criar casa")
  }
  await openSpace(space.id)
  return { ok: true, data: null }
}

/** Link de convite pra Casa aberta. Só quem administra. */
export async function createInvite(): Promise<ActionResult<Invite>> {
  const { space } = await requireViewer()
  try {
    return { ok: true, data: await apiPost<Invite>(`/households/${space.id}/invites`) }
  } catch (err) {
    return failure(err, "convidar")
  }
}

export async function setPayDay(day: number): Promise<ActionResult<null>> {
  if (!Number.isInteger(day) || day < 1 || day > 31) return { ok: false, message: "O dia do pagamento vai de 1 a 31." }
  const { space } = await requireViewer()
  try {
    await apiPatch<Space>(`/households/${space.id}`, { pay_day: day })
  } catch (err) {
    return failure(err, "dia do pagamento")
  }
  revalidatePath("/", "layout")
  return { ok: true, data: null }
}

/** Quem convidou e pra qual Casa, antes de aceitar. */
export async function previewInvite(token: string): Promise<ActionResult<InvitePreview>> {
  if (!TOKEN.test(token)) return { ok: false, message: "Esse link de convite está incompleto." }
  try {
    return { ok: true, data: await apiPost<InvitePreview>("/invites/preview", { token }) }
  } catch (err) {
    return failure(err, "ver convite")
  }
}

/** Entra na Casa e já abre ela. */
export async function acceptInvite(token: string): Promise<ActionResult<null>> {
  if (!TOKEN.test(token)) return { ok: false, message: "Esse link de convite está incompleto." }
  let invite: InvitePreview
  try {
    invite = await apiPost<InvitePreview>("/invites/accept", { token })
  } catch (err) {
    return failure(err, "aceitar convite")
  }
  if (UUID.test(invite.household_id)) await openSpace(invite.household_id)
  redirect("/")
}

export async function logout(): Promise<void> {
  ;(await cookies()).delete(SPACE_COOKIE)
  await signOut({ redirectTo: "/entrar" })
}
