"use client" // error.tsx precisa ser Client Component

import { CloudOff, RotateCw } from "lucide-react"
import { useEffect } from "react"

/**
 * Quando a busca dos dados falha. Diz o que aconteceu e o que fazer,
 * sem mostrar a mensagem técnica pra pessoa. Veja com /?estado=erro.
 *
 * No Next 16 a prop de tentar de novo se chama `retry` (antes era `reset`).
 */
export default function ErrorPage({ error, retry }: { error: unknown; retry: () => void }) {
  useEffect(() => {
    console.error(error)
  }, [error])

  return (
    <section className="flex min-h-[60vh] flex-col items-center justify-center gap-4 text-center">
      <span className="flex size-14 items-center justify-center rounded-2xl ink-border border-border bg-highlight text-highlight-foreground">
        <CloudOff className="size-6" aria-hidden />
      </span>
      <div>
        <h1 className="font-display text-2xl">Não deu pra carregar seus dados</h1>
        <p className="mt-1 text-sm text-muted-foreground">Pode ser a conexão. Seus lançamentos estão seguros.</p>
      </div>
      <button
        type="button"
        onClick={() => retry()}
        className="flex items-center gap-2 rounded-lg ink-border border-border bg-cta px-4 py-2 text-sm font-medium text-cta-foreground"
      >
        <RotateCw className="size-4" aria-hidden />
        Tentar de novo
      </button>
    </section>
  )
}
