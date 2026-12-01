"use client"

// Criar uma Casa: o espaço que se divide com quem mora junto. Quem cria administra.

import { LoaderCircle } from "lucide-react"
import { useState, useTransition } from "react"

import { createCasa } from "@/app/casa/actions"

const field = "w-full rounded-lg ink-border border-border bg-card px-3 py-2.5 text-sm text-card-foreground"

export function CreateCasaForm({ hasCasa }: { hasCasa: boolean }) {
  const [open, setOpen] = useState(!hasCasa)
  const [name, setName] = useState("")
  const [payDay, setPayDay] = useState("")
  const [error, setError] = useState<string | null>(null)
  const [pending, startTransition] = useTransition()

  function onSubmit(e: React.FormEvent) {
    e.preventDefault()
    setError(null)
    startTransition(async () => {
      const res = await createCasa({ name, payDay: payDay ? Number(payDay) : null })
      if (!res.ok) return setError(res.message)
      setName("")
      setPayDay("")
      setOpen(false)
    })
  }

  if (!open) {
    return (
      <button type="button" onClick={() => setOpen(true)} className="self-start text-sm text-primary underline-offset-4 hover:underline">
        Criar outra Casa
      </button>
    )
  }

  return (
    <form onSubmit={onSubmit} className="flex flex-col gap-3 rounded-xl ink-border border-border bg-card p-4 text-card-foreground">
      <div>
        <h2 className="font-display text-base font-medium">Criar uma Casa</h2>
        <p className="mt-0.5 text-xs text-muted-foreground">
          Pras despesas de quem mora junto: aluguel, mercado, contas. Depois você convida as pessoas.
        </p>
      </div>
      <label className="flex flex-col gap-1.5 text-sm font-medium">
        Nome
        <input value={name} onChange={(e) => setName(e.target.value)} required maxLength={60} placeholder="Ex.: Apê da Paulista" className={field} />
      </label>
      <label className="flex flex-col gap-1.5 text-sm font-medium sm:max-w-40">
        <span>
          Dia do pagamento <span className="font-normal text-muted-foreground">(opcional)</span>
        </span>
        <input
          type="number"
          inputMode="numeric"
          min={1}
          max={31}
          value={payDay}
          onChange={(e) => setPayDay(e.target.value)}
          className={field}
        />
      </label>
      {error && (
        <p role="alert" className="text-sm text-destructive">
          {error}
        </p>
      )}
      <button
        type="submit"
        disabled={pending}
        className="inline-flex items-center justify-center gap-2 self-start rounded-lg bg-cta px-5 py-2.5 text-sm font-medium text-cta-foreground disabled:opacity-60"
      >
        {pending && <LoaderCircle className="size-4 animate-spin" aria-hidden />}
        Criar Casa
      </button>
    </form>
  )
}
