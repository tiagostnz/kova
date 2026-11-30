"use client"

// "Desfazer" de um lançamento feito à mão, direto na linha do Extrato.
// Pede confirmação na própria linha: desfazer grava um estorno, e estorno não se desfaz.

import { LoaderCircle } from "lucide-react"
import { useRef, useState, useTransition } from "react"

import { undoEntry } from "@/app/extrato/actions"

export function UndoControl({ transactionId, description }: { transactionId: string; description: string }) {
  const [confirming, setConfirming] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [pending, startTransition] = useTransition()
  const yesRef = useRef<HTMLButtonElement>(null)
  const what = description || "este lançamento"

  function ask() {
    setConfirming(true)
    // Foco vai pro "Sim": quem usa teclado ou leitor de tela cai direto na pergunta.
    requestAnimationFrame(() => yesRef.current?.focus())
  }

  function confirm() {
    setError(null)
    startTransition(async () => {
      const res = await undoEntry(transactionId)
      if (!res.ok) return setError(res.message)
      setConfirming(false)
    })
  }

  const link = "rounded-md text-xs underline-offset-4 hover:underline disabled:opacity-60"
  return (
    <div className="flex flex-col gap-1">
      {confirming ? (
        <div role="group" aria-label={`Desfazer ${what}?`} className="flex flex-wrap items-center gap-3 text-xs">
          <span className="text-muted-foreground">Desfazer? Ele some dos totais, mas fica no histórico.</span>
          <button ref={yesRef} type="button" onClick={confirm} disabled={pending} className={`${link} inline-flex items-center gap-1 font-medium text-destructive`}>
            {pending && <LoaderCircle className="size-3 animate-spin" aria-hidden />}
            Sim, desfazer
          </button>
          <button type="button" onClick={() => setConfirming(false)} disabled={pending} className={`${link} text-primary`}>
            Não
          </button>
        </div>
      ) : (
        <button type="button" onClick={ask} aria-label={`Desfazer ${what}`} className={`${link} self-start text-primary`}>
          Desfazer
        </button>
      )}
      {error && (
        <p role="alert" className="text-xs text-destructive">
          {error}
        </p>
      )}
    </div>
  )
}
