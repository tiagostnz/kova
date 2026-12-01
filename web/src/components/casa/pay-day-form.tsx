"use client"

// Dia do pagamento do espaço aberto: é dele que o herói conta "até dia X".

import { LoaderCircle } from "lucide-react"
import { useState, useTransition } from "react"

import { setPayDay } from "@/app/casa/actions"

export function PayDayForm({ current }: { current: number | null }) {
  const [day, setDay] = useState(current ? String(current) : "")
  const [message, setMessage] = useState<{ ok: boolean; text: string } | null>(null)
  const [pending, startTransition] = useTransition()

  function onSubmit(e: React.FormEvent) {
    e.preventDefault()
    setMessage(null)
    startTransition(async () => {
      const res = await setPayDay(Number(day))
      setMessage(res.ok ? { ok: true, text: "Salvo." } : { ok: false, text: res.message })
    })
  }

  return (
    <form onSubmit={onSubmit} className="flex flex-wrap items-end gap-3">
      <label className="flex flex-col gap-1.5 text-sm font-medium">
        Dia do pagamento
        <input
          type="number"
          inputMode="numeric"
          min={1}
          max={31}
          required
          value={day}
          onChange={(e) => setDay(e.target.value)}
          className="w-24 rounded-lg ink-border border-border bg-card px-3 py-2.5 text-sm text-card-foreground"
        />
      </label>
      <button
        type="submit"
        disabled={pending}
        className="inline-flex items-center gap-2 rounded-lg ink-border border-border bg-card px-4 py-2.5 text-sm font-medium text-card-foreground disabled:opacity-60"
      >
        {pending && <LoaderCircle className="size-4 animate-spin" aria-hidden />}
        Salvar
      </button>
      <p role="status" className={message && !message.ok ? "text-sm text-destructive" : "text-sm text-muted-foreground"}>
        {message?.text}
      </p>
    </form>
  )
}
