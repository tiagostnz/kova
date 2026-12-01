// Chamada crua pra API em Go, já assinada em nome de alguém. Quem decide QUEM é o
// client.ts (pela sessão) ou o login (auth.ts, no primeiro acesso). Só no servidor.
//
// O token é um JWT de 5 minutos, HS256, assinado com KOVA_API_SECRET (o mesmo valor
// que a API usa pra conferir). Ele só existe entre o servidor do Next e a API: o
// navegador nunca vê.

import "server-only"

import { SignJWT } from "jose"

const baseURL = process.env.KOVA_API_URL ?? "http://localhost:4000"

/** Erro no formato da API: {"error": {"code", "message"}}. */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
    options?: ErrorOptions,
  ) {
    super(message, options)
    this.name = "ApiError"
  }
}

function secret(): Uint8Array {
  const value = process.env.KOVA_API_SECRET ?? ""
  if (value.length < 32) throw new Error("Defina KOVA_API_SECRET (o mesmo da API) no web/.env.local")
  return new TextEncoder().encode(value)
}

/** O token que diz à API quem está chamando. `subject` = "google:1234" ou "dev:tiago". */
async function tokenFor(subject: string): Promise<string> {
  return new SignJWT({})
    .setProtectedHeader({ alg: "HS256" })
    .setSubject(subject)
    .setIssuer("kova-web")
    .setAudience("kova-api")
    .setIssuedAt()
    .setExpirationTime("5m")
    .sign(secret())
}

export async function requestAs<T>(subject: string, path: string, init: RequestInit, timeoutMs = 5000): Promise<T> {
  const headers = new Headers(init.headers)
  headers.set("Authorization", `Bearer ${await tokenFor(subject)}`)

  let res: Response
  try {
    res = await fetch(baseURL + path, {
      ...init,
      headers,
      // Dinheiro muda a toda hora: nunca servir resposta guardada.
      cache: "no-store",
      // API travada não pode travar a tela: no tempo limite cai na tela de erro.
      signal: AbortSignal.timeout(timeoutMs),
    })
  } catch (cause) {
    throw new ApiError(0, "unreachable", `API fora do ar em ${baseURL}`, { cause })
  }

  if (!res.ok) {
    const body = await res.json().catch(() => null)
    throw new ApiError(res.status, body?.error?.code ?? "unknown", body?.error?.message ?? res.statusText)
  }
  if (res.status === 204) return undefined as T
  return res.json() as Promise<T>
}

/** JSON no corpo (ou nenhum corpo). */
export function jsonInit(method: string, body?: unknown): RequestInit {
  return {
    method,
    headers: { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  }
}
