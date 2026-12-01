// Chamadas pra API em Go em nome de quem está logado. Só rodam no SERVIDOR do Next:
// - o navegador nunca fala direto com a API, então não precisa de CORS e a API
//   continua escutando só em localhost;
// - o token (raw.ts) e os ids dos espaços não vão pro navegador.
//
// Sem login, manda pra /entrar.

import "server-only"

import { redirect } from "next/navigation"

import { auth } from "@/auth"
import { jsonInit, requestAs } from "./raw"

export { ApiError } from "./raw"

async function subject(): Promise<string> {
  const session = await auth()
  if (!session?.subject) redirect("/entrar")
  return session.subject
}

export async function apiGet<T>(path: string): Promise<T> {
  return requestAs<T>(await subject(), path, { method: "GET" })
}

/** POST com corpo JSON (ou sem corpo). */
export async function apiPost<T>(path: string, body?: unknown): Promise<T> {
  return requestAs<T>(await subject(), path, jsonInit("POST", body))
}

/** POST multipart (upload de arquivo). O fetch monta o Content-Type com o boundary. */
export async function apiPostForm<T>(path: string, form: FormData): Promise<T> {
  return requestAs<T>(await subject(), path, { method: "POST", body: form }, 15000)
}

/** PATCH com corpo JSON. Algumas rotas respondem 204 (sem corpo). */
export async function apiPatch<T = void>(path: string, body: unknown): Promise<T> {
  return requestAs<T>(await subject(), path, jsonInit("PATCH", body))
}
