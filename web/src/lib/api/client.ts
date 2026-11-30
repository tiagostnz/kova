// Chamadas pra API em Go. Só rodam no SERVIDOR do Next (server-only):
// - o navegador nunca fala direto com a API, então não precisa de CORS e a API
//   continua escutando só em localhost;
// - o id da casa (e, na fase 1b, o token de login) não vai pro navegador.

import "server-only"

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

export function apiGet<T>(path: string): Promise<T> {
  return request<T>(path, { method: "GET" })
}

/** POST com corpo JSON (ou sem corpo). */
export function apiPost<T>(path: string, body?: unknown): Promise<T> {
  return request<T>(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
}

/** POST multipart (upload de arquivo). O fetch monta o Content-Type com o boundary. */
export function apiPostForm<T>(path: string, form: FormData): Promise<T> {
  return request<T>(path, { method: "POST", body: form }, 15000)
}

/** PATCH com corpo JSON. A API responde 204 (sem corpo) quando dá certo. */
export function apiPatch(path: string, body: unknown): Promise<void> {
  return request<void>(path, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  })
}

async function request<T>(path: string, init: RequestInit, timeoutMs = 5000): Promise<T> {
  let res: Response
  try {
    res = await fetch(baseURL + path, {
      ...init,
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
