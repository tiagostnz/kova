// Chamadas pra API em Go. Só rodam no SERVIDOR do Next (server-only):
// - o navegador nunca fala direto com a API, então não precisa de CORS e a API
//   continua escutando só em localhost;
// - o id da casa (e, na fase 1b, o token de login) não vai pro navegador.

import "server-only"

const baseURL = process.env.ANNONA_API_URL ?? "http://localhost:4000"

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

export async function apiGet<T>(path: string): Promise<T> {
  let res: Response
  try {
    res = await fetch(baseURL + path, {
      // Dinheiro muda a toda hora: nunca servir resposta guardada.
      cache: "no-store",
      // API travada não pode travar a tela: em 5s cai na tela de erro.
      signal: AbortSignal.timeout(5000),
    })
  } catch (cause) {
    throw new ApiError(0, "unreachable", `API fora do ar em ${baseURL}`, { cause })
  }

  if (!res.ok) {
    const body = await res.json().catch(() => null)
    throw new ApiError(res.status, body?.error?.code ?? "unknown", body?.error?.message ?? res.statusText)
  }
  return res.json() as Promise<T>
}
