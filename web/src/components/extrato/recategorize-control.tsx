"use client"

// Trocar a categoria de um lançamento importado, direto na linha do Extrato.
// O que está "A classificar" já aparece com o seletor aberto (é o que pede ação);
// o resto mostra a categoria como um botão discreto que abre o seletor.

import { ChevronDown, LoaderCircle } from "lucide-react"
import { useState, useTransition } from "react"

import { recategorize } from "@/app/extrato/actions"
import type { Account } from "@/lib/api/types"
import { optionGroups } from "@/lib/import-options"
import { cn } from "@/lib/utils"

type Props = {
  transactionId: string
  description: string
  /** Conta do outro lado hoje (a categoria). */
  currentAccountId: string
  statementAccountId: string
  /** Valor do ponto de vista da conta do extrato (negativo = saiu dela). */
  statementCents: number
  accounts: Account[]
  unclassified: boolean
}

export function RecategorizeControl({
  transactionId,
  description,
  currentAccountId,
  statementAccountId,
  statementCents,
  accounts,
  unclassified,
}: Props) {
  const [open, setOpen] = useState(unclassified)
  const [error, setError] = useState<string | null>(null)
  const [pending, startTransition] = useTransition()

  const current = accounts.find((a) => a.id === currentAccountId)
  // A conta "A classificar" do mesmo sentido (saída ou entrada), se já existir.
  const systemKey = statementCents < 0 ? "unclassified_expense" : "unclassified_income"
  const unclassifiedAccount = accounts.find((a) => a.system_key === systemKey)
  const groups = optionGroups(accounts, statementAccountId, statementCents)

  function onChange(accountId: string) {
    setError(null)
    startTransition(async () => {
      const res = await recategorize(transactionId, accountId)
      if (!res.ok) return setError(res.message)
      if (accountId !== unclassifiedAccount?.id) setOpen(false)
    })
  }

  if (!open) {
    return (
      <button
        type="button"
        onClick={() => setOpen(true)}
        aria-label={`Trocar a categoria de ${description || "lançamento"} (hoje: ${current?.name ?? "sem categoria"})`}
        className="inline-flex items-center gap-1 rounded-md text-xs text-primary underline-offset-4 hover:underline"
      >
        {current?.name ?? "Sem categoria"}
        <ChevronDown className="size-3" aria-hidden />
      </button>
    )
  }

  return (
    <div className="flex flex-col gap-1">
      <div className="flex items-center gap-2">
        <select
          aria-label={`Categoria de ${description || "lançamento sem descrição"}`}
          value={currentAccountId}
          disabled={pending}
          onChange={(e) => onChange(e.target.value)}
          className={cn(
            "w-full rounded-lg ink-border border-border bg-card px-3 py-2 text-sm text-card-foreground disabled:opacity-60",
            unclassified && "border-primary",
          )}
        >
          {unclassifiedAccount && <option value={unclassifiedAccount.id}>A classificar</option>}
          {groups.map((g) => (
            <optgroup key={g.label} label={g.label}>
              {g.options.map((o) => (
                <option key={o.value} value={o.value}>
                  {o.label}
                </option>
              ))}
            </optgroup>
          ))}
        </select>
        {pending && <LoaderCircle className="size-4 shrink-0 animate-spin text-muted-foreground" aria-label="Salvando" />}
      </div>
      {error && (
        <p role="alert" className="text-xs text-destructive">
          {error}
        </p>
      )}
    </div>
  )
}
