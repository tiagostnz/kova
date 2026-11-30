/** O que uma Server Action devolve pra tela: o dado, ou uma mensagem pra pessoa. */
export type ActionResult<T> = { ok: true; data: T } | { ok: false; message: string }
