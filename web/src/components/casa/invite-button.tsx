"use client"

// Gera o link de convite e deixa copiar pra mandar no WhatsApp. O link só aparece
// aqui, uma vez: o banco guarda só o hash dele.

import { Check, Copy, LoaderCircle, UserPlus } from "lucide-react"
import { useState, useTransition } from "react"

import { createInvite } from "@/app/casa/actions"

export function InviteButton() {
  const [link, setLink] = useState<string | null>(null)
  const [copied, setCopied] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [pending, startTransition] = useTransition()

  function generate() {
    setError(null)
    setCopied(false)
    startTransition(async () => {
      const res = await createInvite()
      if (!res.ok) return setError(res.message)
      setLink(`${window.location.origin}/convite/${res.data.token}`)
    })
  }

  async function copy() {
    if (!link) return
    try {
      await navigator.clipboard.writeText(link)
      setCopied(true)
    } catch {
      setCopied(false)
    }
  }

  return (
    <div className="flex flex-col gap-2">
      <button
        type="button"
        onClick={generate}
        disabled={pending}
        className="inline-flex items-center gap-2 self-start rounded-lg bg-cta px-4 py-2.5 text-sm font-medium text-cta-foreground disabled:opacity-60"
      >
        {pending ? <LoaderCircle className="size-4 animate-spin" aria-hidden /> : <UserPlus className="size-4" aria-hidden />}
        {link ? "Gerar outro link" : "Convidar alguém"}
      </button>
      {link && (
        <div className="flex flex-col gap-1.5">
          <div className="flex items-center gap-2">
            <input
              readOnly
              value={link}
              aria-label="Link de convite"
              onFocus={(e) => e.currentTarget.select()}
              className="min-w-0 flex-1 rounded-lg ink-border border-border bg-card px-3 py-2 text-xs text-card-foreground"
            />
            <button
              type="button"
              onClick={copy}
              className="inline-flex shrink-0 items-center gap-1.5 rounded-lg ink-border border-border bg-card px-3 py-2 text-xs font-medium text-card-foreground"
            >
              {copied ? <Check className="size-3.5" aria-hidden /> : <Copy className="size-3.5" aria-hidden />}
              {copied ? "Copiado" : "Copiar"}
            </button>
          </div>
          <p className="text-xs text-muted-foreground">Vale uma vez, por 7 dias. Quem abrir entra na Casa e pode lançar.</p>
        </div>
      )}
      {error && (
        <p role="alert" className="text-sm text-destructive">
          {error}
        </p>
      )}
    </div>
  )
}
