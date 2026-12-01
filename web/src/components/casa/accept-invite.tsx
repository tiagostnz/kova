"use client"

import { LoaderCircle } from "lucide-react"
import { useState, useTransition } from "react"

import { acceptInvite } from "@/app/casa/actions"

export function AcceptInvite({ token }: { token: string }) {
  const [error, setError] = useState<string | null>(null)
  const [pending, startTransition] = useTransition()

  function accept() {
    setError(null)
    startTransition(async () => {
      // Dando certo, a action já abre a Casa e manda pra tela inicial.
      const res = await acceptInvite(token)
      if (!res.ok) setError(res.message)
    })
  }

  return (
    <div className="flex flex-col gap-2">
      <button
        type="button"
        onClick={accept}
        disabled={pending}
        className="inline-flex items-center gap-2 rounded-lg bg-cta px-5 py-2.5 text-sm font-medium text-cta-foreground disabled:opacity-60"
      >
        {pending && <LoaderCircle className="size-4 animate-spin" aria-hidden />}
        Entrar na Casa
      </button>
      {error && (
        <p role="alert" className="text-sm text-destructive first-letter:uppercase">
          {error}
        </p>
      )}
    </div>
  )
}
