// Quem está usando e qual espaço está aberto (o pessoal ou uma Casa).
//
// O espaço aberto fica num cookie (só o id). Ele é só uma preferência: quem garante
// que a pessoa pode ver aquele espaço é a API. Se o cookie apontar pra um espaço
// que não é dela (ou que ela deixou), cai no pessoal.

import "server-only"

import { cookies } from "next/headers"
import { redirect } from "next/navigation"
import { connection } from "next/server"
import { cache } from "react"

import { auth } from "@/auth"
import { apiGet } from "@/lib/api/client"
import type { Me, Space } from "@/lib/api/types"

export const SPACE_COOKIE = "kova_espaco"

/**
 * Dados falsos (lib/data/mock.ts), sem login, sem banco e sem API: pra mexer no visual.
 * Liga com KOVA_MOCK=1 no web/.env.local.
 */
export function isMockMode(): boolean {
  return process.env.KOVA_MOCK === "1"
}

export type Viewer = {
  name: string
  /** "Tiago Borges" → "Tiago", pro "Oi, Tiago!". */
  firstName: string
  spaces: Space[]
  /** O espaço aberto agora. */
  space: Space
}

/** Quem está logado, ou null. Uma busca por requisição (cache do React). */
export const getViewer = cache(async (): Promise<Viewer | null> => {
  // Depende de quem está pedindo: nunca pré-renderizar (o Auth.js usa números
  // aleatórios pra ler a sessão, e o Next 16 recusa isso no build).
  await connection()
  if (isMockMode()) return null
  const session = await auth()
  if (!session?.subject) return null

  const me = await apiGet<Me>("/me")
  const chosen = (await cookies()).get(SPACE_COOKIE)?.value
  const space = me.spaces.find((s) => s.id === chosen) ?? me.spaces[0]
  return { name: me.name, firstName: me.name.split(/\s+/)[0] || me.name, spaces: me.spaces, space }
})

/** O id do espaço aberto, pra gravar. Null em modo de dados falsos. */
export async function activeSpaceId(): Promise<string | null> {
  return (await getViewer())?.space.id ?? null
}

/** Nome do espaço como aparece na tela: o pessoal é sempre "Meu". */
export function spaceLabel(space: Pick<Space, "kind" | "name">): string {
  return space.kind === "personal" ? "Meu" : space.name
}

/** Como getViewer, mas sem login manda pra /entrar. Só fora do modo de dados falsos. */
export async function requireViewer(): Promise<Viewer> {
  const viewer = await getViewer()
  if (!viewer) redirect("/entrar")
  return viewer
}
