"use client"

// Lançar à mão: Saiu, Entrou, Guardei ou Transferi, numa tela só.
// O que cada aba grava e quais contas aparecem vem de lib/entry-form.ts (testado);
// aqui é só a tela. Depois de salvar, o formulário fica pronto pro próximo, na mesma
// aba e com as mesmas contas (quem lança à mão costuma lançar vários seguidos).
// Gasto no cartão ganha o "Em quantas vezes": em 2x ou mais vira compra parcelada.

import { CheckCircle2, LoaderCircle } from "lucide-react"
import Link from "next/link"
import { useId, useRef, useState, useTransition } from "react"

import { createEntry } from "@/app/lancar/actions"
import type { Account } from "@/lib/api/types"
import {
  ENTRY_KINDS,
  canSplit,
  entrySpec,
  validateEntry,
  type EntryField,
  type EntryKind,
  type Side,
} from "@/lib/entry-form"
import { INSTALLMENT_OPTIONS, installmentHint } from "@/lib/installments"
import { formatBRL, parseBRL } from "@/lib/money"
import { cn } from "@/lib/utils"

type Field = EntryField

const field =
  "w-full rounded-lg ink-border border-border bg-card px-3 py-2.5 text-sm text-card-foreground aria-[invalid=true]:border-destructive"
const placeholders: Record<EntryKind, string> = {
  saiu: "Ex.: almoço com a turma",
  entrou: "Ex.: salário de novembro",
  guardei: "Ex.: guardei o troco",
  transferi: "Ex.: paguei a fatura",
}

/**
 * Mantém a conta escolhida se ela ainda vale na aba nova; senão, a primeira que não
 * seja `avoid` (no Transferi, o destino não começa igual à origem).
 */
function keep(current: string, side: Side, avoid?: string): string {
  if (current !== avoid && side.options.some((o) => o.value === current)) return current
  return (side.options.find((o) => o.value !== avoid) ?? side.options[0])?.value ?? ""
}

export function EntryForm({ accounts, today, initialKind }: { accounts: Account[]; today: string; initialKind: EntryKind }) {
  const [kind, setKind] = useState(initialKind)
  const spec = entrySpec(kind, accounts)
  const [fromId, setFromId] = useState(() => keep("", spec.from))
  const [toId, setToId] = useState(() => keep("", spec.to, keep("", spec.from)))
  const [amount, setAmount] = useState("")
  const [description, setDescription] = useState("")
  const [occurredOn, setOccurredOn] = useState(today)
  const [installments, setInstallments] = useState(1)
  const [requestId, setRequestId] = useState(() => crypto.randomUUID())
  const [errors, setErrors] = useState<Partial<Record<Field, string>>>({})
  const [serverError, setServerError] = useState<string | null>(null)
  const [saved, setSaved] = useState<string | null>(null)
  const [pending, startTransition] = useTransition()
  const amountRef = useRef<HTMLInputElement>(null)
  const id = useId()
  // Só aparece (e só vale) quando o gasto sai do cartão.
  const splittable = canSplit(kind, fromId, accounts)
  const n = splittable ? installments : 1
  const previewCents = parseBRL(amount)

  function changeKind(next: EntryKind) {
    const nextSpec = entrySpec(next, accounts)
    setKind(next)
    const from = keep(fromId, nextSpec.from)
    setFromId(from)
    setToId((t) => keep(t, nextSpec.to, from))
    setErrors({})
  }

  function onSubmit(e: React.FormEvent) {
    e.preventDefault()
    setServerError(null)
    setSaved(null)
    const amountCents = parseBRL(amount)
    const found = validateEntry({ kind, amountCents, fromId, toId, occurredOn, description, installments: n }, today)
    setErrors(found)
    if (Object.keys(found).length > 0 || amountCents === null) {
      amountRef.current?.focus()
      return
    }
    startTransition(async () => {
      const res = await createEntry({ kind, amountCents, fromId, toId, occurredOn, description, installments: n, requestId })
      if (!res.ok) return setServerError(res.message)
      const to = spec.to.options.find((o) => o.value === toId)?.label
      setSaved(`${spec.tab} ${formatBRL(amountCents)}${n > 1 ? ` em ${n}x` : ""}${to ? ` · ${to}` : ""}`)
      // Pronto pro próximo: valor e descrição limpos, à vista, chave nova (é outro lançamento).
      setAmount("")
      setDescription("")
      setInstallments(1)
      setRequestId(crypto.randomUUID())
      amountRef.current?.focus()
    })
  }

  const errorOf = (f: Field) =>
    errors[f] && (
      <span id={`${id}-${f}-error`} className="text-xs font-normal text-destructive">
        {errors[f]}
      </span>
    )
  const invalid = (f: Field) => ({
    "aria-invalid": errors[f] ? true : undefined,
    "aria-describedby": errors[f] ? `${id}-${f}-error` : undefined,
  })

  return (
    <form onSubmit={onSubmit} noValidate className="mt-4 flex flex-col gap-5">
      <div>
        <h1 className="font-display text-2xl">Lançar à mão</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Pro que não vem no extrato: dinheiro vivo, um Pix rápido, o que você guardou.
        </p>
      </div>

      {/* Abas como rádios: setas do teclado trocam, e o leitor de tela anuncia "1 de 4". */}
      <fieldset>
        <legend className="sr-only">O que aconteceu</legend>
        <div className="grid grid-cols-4 gap-1 rounded-xl ink-border border-border bg-card p-1">
          {ENTRY_KINDS.map((k) => (
            <label
              key={k}
              className={cn(
                "cursor-pointer rounded-lg px-2 py-2 text-center text-sm font-medium text-muted-foreground has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-ring",
                k === kind && "bg-cta text-cta-foreground",
              )}
            >
              <input
                type="radio"
                name="kind"
                value={k}
                checked={k === kind}
                onChange={() => changeKind(k)}
                className="sr-only"
              />
              {entrySpec(k, []).tab}
            </label>
          ))}
        </div>
      </fieldset>

      {spec.missing ? (
        <p className="rounded-lg ink-border border-border bg-card px-3 py-3 text-sm text-muted-foreground">{spec.missing}</p>
      ) : (
        <>
          <label className="flex flex-col gap-1.5 text-sm font-medium">
            {n > 1 ? "Valor total" : "Valor"}
            <span className="relative">
              <span className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-muted-foreground" aria-hidden>
                R$
              </span>
              <input
                ref={amountRef}
                value={amount}
                onChange={(e) => setAmount(e.target.value)}
                inputMode="decimal"
                autoComplete="off"
                autoFocus
                placeholder="0,00"
                className={cn(field, "pl-10 font-display text-lg")}
                {...invalid("amount")}
              />
            </span>
            {errorOf("amount")}
          </label>

          <div className="grid gap-4 sm:grid-cols-2">
            <AccountSelect side={spec.from} value={fromId} onChange={setFromId} extra={invalid("from")} error={errorOf("from")} />
            <AccountSelect side={spec.to} value={toId} onChange={setToId} extra={invalid("to")} error={errorOf("to")} />
          </div>

          {splittable && (
            <label className="flex flex-col gap-1.5 text-sm font-medium sm:max-w-56">
              Em quantas vezes
              <select
                value={installments}
                onChange={(e) => setInstallments(Number(e.target.value))}
                className={field}
                {...invalid("installments")}
              >
                {INSTALLMENT_OPTIONS.map((k) => (
                  <option key={k} value={k}>
                    {k === 1 ? "À vista" : `${k}x`}
                  </option>
                ))}
              </select>
              {n > 1 && previewCents !== null && previewCents >= n && (
                <span className="text-xs font-normal text-muted-foreground">
                  {installmentHint(previewCents, n)}
                </span>
              )}
              {errorOf("installments")}
            </label>
          )}

          <label className="flex flex-col gap-1.5 text-sm font-medium">
            <span>
              Descrição <span className="font-normal text-muted-foreground">(opcional)</span>
            </span>
            <input
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              maxLength={200}
              placeholder={placeholders[kind]}
              className={field}
            />
          </label>

          <label className="flex flex-col gap-1.5 text-sm font-medium sm:max-w-56">
            {n > 1 ? "Data da compra" : "Quando"}
            <input
              type="date"
              value={occurredOn}
              max={today}
              onChange={(e) => setOccurredOn(e.target.value)}
              className={field}
              {...invalid("date")}
            />
            {n > 1 && (
              <span className="text-xs font-normal text-muted-foreground">
                A 1ª parcela entra nesse dia; as outras, no mesmo dia dos meses seguintes.
              </span>
            )}
            {errorOf("date")}
          </label>

          {serverError && (
            <p role="alert" className="rounded-lg ink-border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-destructive">
              {serverError}
            </p>
          )}

          <div className="flex flex-wrap items-center gap-3">
            <button
              type="submit"
              disabled={pending}
              className="inline-flex items-center justify-center gap-2 rounded-lg bg-cta px-5 py-2.5 text-sm font-medium text-cta-foreground disabled:opacity-60"
            >
              {pending && <LoaderCircle className="size-4 animate-spin" aria-hidden />}
              Salvar
            </button>
            <p role="status" className="flex items-center gap-1.5 text-sm text-muted-foreground">
              {saved && (
                <>
                  <CheckCircle2 className="size-4 text-money-in" aria-hidden />
                  Salvo: {saved}.{" "}
                  <Link href="/extrato" className="text-primary underline-offset-4 hover:underline">
                    Ver no Extrato
                  </Link>
                </>
              )}
            </p>
          </div>
        </>
      )}
    </form>
  )
}

function AccountSelect({
  side,
  value,
  onChange,
  extra,
  error,
}: {
  side: Side
  value: string
  onChange: (v: string) => void
  extra: Record<string, unknown>
  error: React.ReactNode
}) {
  return (
    <label className="flex flex-col gap-1.5 text-sm font-medium">
      {side.label}
      <select value={value} onChange={(e) => onChange(e.target.value)} className={field} {...extra}>
        {side.options.map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </select>
      {error}
    </label>
  )
}
