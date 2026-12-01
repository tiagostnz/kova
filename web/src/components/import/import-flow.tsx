"use client"

// Importar extrato em 3 passos, na mesma tela:
//   1. escolher a conta e o arquivo;
//   2. prévia: cada linha com a categoria sugerida, que a pessoa pode trocar ou pular;
//   3. resultado.
// O arquivo fica guardado só aqui no navegador entre a prévia e a confirmação
// (ver api/internal/httpapi/imports.go: a API não guarda prévia).

import { CheckCircle2, FileUp, Link2, LoaderCircle } from "lucide-react"
import Link from "next/link"
import { useEffect, useId, useMemo, useRef, useState, useTransition } from "react"

import { confirmImport, previewImport } from "@/app/importar/actions"
import { Money } from "@/components/money"
import type { Account, ImportPreview, ImportResult } from "@/lib/api/types"
import { relativeDayLabel } from "@/lib/dates"
import { SAME, SKIP, UNCLASSIFIED, importableAccounts, optionGroups } from "@/lib/import-options"
import { cn } from "@/lib/utils"

type Step = { name: "pick" } | { name: "preview"; preview: ImportPreview } | { name: "done"; result: ImportResult }

const layoutLabel: Record<ImportPreview["layout"], string> = {
  nubank_conta: "Extrato da conta Nubank",
  nubank_cartao: "Fatura do cartão Nubank",
}

const primaryButton =
  "inline-flex items-center justify-center gap-2 rounded-lg bg-cta px-4 py-2.5 text-sm font-medium text-cta-foreground disabled:opacity-60"
const secondaryButton = "inline-flex items-center justify-center rounded-lg ink-border border-border px-4 py-2.5 text-sm font-medium"
const field = "w-full rounded-lg ink-border border-border bg-card px-3 py-2.5 text-sm text-card-foreground"

export function ImportFlow({ accounts, today }: { accounts: Account[]; today: string }) {
  const sources = useMemo(() => importableAccounts(accounts), [accounts])
  const [step, setStep] = useState<Step>({ name: "pick" })
  const [accountId, setAccountId] = useState(sources[0]?.id ?? "")
  const [file, setFile] = useState<File | null>(null)
  const [choices, setChoices] = useState<Record<string, string>>({})
  const [error, setError] = useState<string | null>(null)
  const [pending, startTransition] = useTransition()

  // Leitor de tela: a cada passo, o foco vai pro título novo.
  const headingRef = useRef<HTMLHeadingElement>(null)
  useEffect(() => headingRef.current?.focus(), [step.name])

  function formData(extra?: Record<string, string>) {
    const form = new FormData()
    form.set("account_id", accountId)
    if (file) form.set("file", file)
    for (const [k, v] of Object.entries(extra ?? {})) form.set(k, v)
    return form
  }

  function onPreview(e: React.FormEvent) {
    e.preventDefault()
    setError(null)
    startTransition(async () => {
      const res = await previewImport(formData())
      if (!res.ok) return setError(res.message)
      // Começa com a sugestão de cada linha (ou "A classificar"); duplicadas não entram.
      // Se a linha já está no Kova (por outro extrato, ou é parcela lançada à mão),
      // começa como "é o mesmo".
      const initial: Record<string, string> = {}
      for (const row of res.data.rows) {
        if (!row.duplicate) {
          initial[row.key] = row.mirror || row.installment ? SAME : (row.suggested_account_id ?? UNCLASSIFIED)
        }
      }
      setChoices(initial)
      setStep({ name: "preview", preview: res.data })
    })
  }

  function onConfirm() {
    setError(null)
    // "A classificar" vai como ausência de escolha: a API decide se é de saída ou de entrada.
    const sent = Object.fromEntries(Object.entries(choices).filter(([, v]) => v !== UNCLASSIFIED))
    startTransition(async () => {
      const res = await confirmImport(formData({ choices: JSON.stringify(sent) }))
      if (!res.ok) return setError(res.message)
      setStep({ name: "done", result: res.data })
    })
  }

  function restart() {
    setFile(null)
    setChoices({})
    setError(null)
    setStep({ name: "pick" })
  }

  const errorBox = error && (
    <p role="alert" className="rounded-lg ink-border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-destructive">
      {error}
    </p>
  )

  if (step.name === "done") {
    const r = step.result
    return (
      <section className="mt-4 flex flex-col items-start gap-4 rounded-2xl ink-border border-border bg-card p-6 text-card-foreground">
        <span className="flex size-12 items-center justify-center rounded-xl bg-highlight text-highlight-foreground">
          <CheckCircle2 className="size-6" aria-hidden />
        </span>
        <div>
          <h1 ref={headingRef} tabIndex={-1} className="font-display text-2xl outline-none">
            {r.imported > 0
              ? `${r.imported} ${r.imported === 1 ? "lançamento importado" : "lançamentos importados"}`
              : r.linked > 0
                ? "Extrato conferido"
                : "Nada novo pra importar"}
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            {r.linked > 0 &&
              `${r.linked} já ${r.linked === 1 ? "estava" : "estavam"} no Kova (outro extrato ou parcela lançada à mão) e não ${r.linked === 1 ? "foi duplicado" : "foram duplicados"}. `}
            {r.skipped_existing > 0 && `${r.skipped_existing} já estavam no Kova. `}
            {r.skipped_by_you > 0 && `${r.skipped_by_you} você deixou de fora. `}
            O que ficou &ldquo;A classificar&rdquo; dá pra ajustar depois.
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Link href="/" className={primaryButton}>
            Ver na tela inicial
          </Link>
          <button type="button" onClick={restart} className={secondaryButton}>
            Importar outro
          </button>
        </div>
      </section>
    )
  }

  if (step.name === "preview") {
    const { preview } = step
    const fresh = preview.rows.filter((r) => !r.duplicate)
    const toImport = fresh.filter((r) => choices[r.key] !== SKIP && choices[r.key] !== SAME).length
    const toLink = fresh.filter((r) => choices[r.key] === SAME).length
    const dates = preview.rows.map((r) => r.occurred_on).sort()
    const nameOf = (id: string) => accounts.find((a) => a.id === id)?.name ?? "outra conta"

    const confirmBar = (
      <div className="flex flex-wrap gap-2">
        <button type="button" onClick={onConfirm} disabled={pending || toImport + toLink === 0} className={primaryButton}>
          {pending && <LoaderCircle className="size-4 animate-spin" aria-hidden />}
          {toImport > 0
            ? `Importar ${toImport} ${toImport === 1 ? "lançamento" : "lançamentos"}`
            : toLink > 0
              ? "Confirmar"
              : "Nada pra importar"}
        </button>
        <button type="button" onClick={restart} disabled={pending} className={secondaryButton}>
          Voltar
        </button>
      </div>
    )

    return (
      <section className="mt-4 flex flex-col gap-5">
        <div className="flex flex-col gap-3">
          <div>
            <h1 ref={headingRef} tabIndex={-1} className="font-display text-2xl outline-none">
              Confira antes de importar
            </h1>
            <p className="mt-1 text-sm text-muted-foreground">
              {layoutLabel[preview.layout]} · {relativeDayLabel(dates[0], today)} a {relativeDayLabel(dates[dates.length - 1], today)}
              <br />
              {preview.new} {preview.new === 1 ? "novo" : "novos"}
              {preview.duplicates > 0 && ` · ${preview.duplicates} já ${preview.duplicates === 1 ? "estava" : "estavam"} no Kova`}
              {preview.mirrors > 0 && ` · ${preview.mirrors} também no extrato de outra conta`}
              {preview.installments > 0 &&
                ` · ${preview.installments} ${preview.installments === 1 ? "parcela que você já lançou" : "parcelas que você já lançou"}`}
            </p>
          </div>
          {errorBox}
          {confirmBar}
        </div>

        <ul className="divide-y divide-hairline rounded-xl ink-border border-border bg-card text-card-foreground">
          {preview.rows.map((row) => (
            <PreviewRow
              key={row.key}
              row={row}
              today={today}
              value={choices[row.key]}
              mirrorFrom={row.mirror ? nameOf(row.mirror.statement_account_id) : undefined}
              importedName={nameOf(preview.account_id)}
              groups={optionGroups(accounts, preview.account_id, row.amount_cents)}
              onChange={(v) => setChoices((c) => ({ ...c, [row.key]: v }))}
            />
          ))}
        </ul>

        {fresh.length > 6 && confirmBar}
      </section>
    )
  }

  // Passo 1: conta + arquivo.
  return (
    <form onSubmit={onPreview} className="mt-4 flex flex-col gap-5">
      <div>
        <h1 ref={headingRef} tabIndex={-1} className="font-display text-2xl outline-none">
          Importar extrato
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Aceita o CSV da conta e o da fatura do cartão do Nubank. Nada é gravado antes de você conferir.
        </p>
      </div>

      {sources.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          Cadastre primeiro a conta ou o cartão de onde vem o extrato.
        </p>
      ) : (
        <>
          <label className="flex flex-col gap-1.5 text-sm font-medium">
            De qual conta é o extrato?
            <select value={accountId} onChange={(e) => setAccountId(e.target.value)} className={field}>
              {sources.map((a) => (
                <option key={a.id} value={a.id}>
                  {a.name}
                  {a.kind === "liability" ? " (cartão)" : ""}
                </option>
              ))}
            </select>
          </label>

          <FilePicker file={file} onChange={setFile} />
          {errorBox}

          <div>
            <button type="submit" disabled={pending || !file || !accountId} className={primaryButton}>
              {pending && <LoaderCircle className="size-4 animate-spin" aria-hidden />}
              Ver prévia
            </button>
          </div>
        </>
      )}
    </form>
  )
}

function FilePicker({ file, onChange }: { file: File | null; onChange: (f: File | null) => void }) {
  const id = useId()
  return (
    <div className="flex flex-col gap-1.5">
      <span className="text-sm font-medium" id={`${id}-label`}>
        Arquivo
      </span>
      {/* O input fica escondido mas focável; o rótulo é a área clicável. */}
      <label
        htmlFor={id}
        className="flex cursor-pointer items-center gap-3 rounded-xl border-2 border-dashed border-border bg-card px-4 py-5 text-sm text-card-foreground focus-within:ring-2 focus-within:ring-ring"
      >
        <span className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-highlight text-highlight-foreground">
          <FileUp className="size-5" aria-hidden />
        </span>
        <span className="min-w-0">
          <span className="block truncate font-medium">{file ? file.name : "Escolher arquivo .csv"}</span>
          <span className="block text-xs text-muted-foreground">
            No app do Nubank: extrato ou fatura → exportar → CSV
          </span>
        </span>
        <input
          id={id}
          type="file"
          accept=".csv,text/csv"
          aria-labelledby={`${id}-label`}
          className="sr-only"
          onChange={(e) => onChange(e.target.files?.[0] ?? null)}
        />
      </label>
    </div>
  )
}

function PreviewRow({
  row,
  today,
  value,
  mirrorFrom,
  importedName,
  groups,
  onChange,
}: {
  row: ImportPreview["rows"][number]
  today: string
  value: string | undefined
  /** Nome da conta do outro extrato onde esta linha já apareceu. */
  mirrorFrom: string | undefined
  importedName: string
  groups: ReturnType<typeof optionGroups>
  onChange: (value: string) => void
}) {
  const skipped = value === SKIP
  const same = value === SAME
  return (
    <li className={cn("flex flex-col gap-2 px-3.5 py-3", (row.duplicate || skipped) && "opacity-60")}>
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <p className={cn("line-clamp-2 font-medium break-words", skipped && "line-through")}>
            {row.description || "Sem descrição"}
          </p>
          <p className="text-xs text-muted-foreground">{relativeDayLabel(row.occurred_on, today)}</p>
        </div>
        <Money
          cents={row.amount_cents}
          signed
          className={cn("text-sm font-medium", row.amount_cents > 0 && "text-money-in")}
        />
      </div>

      {row.mirror && mirrorFrom && (
        // Ex.: "Pagamento recebido" na fatura = "Pagamento de fatura" na conta.
        <p className="flex items-start gap-1.5 text-xs text-muted-foreground">
          <Link2 className="mt-px size-3.5 shrink-0" aria-hidden />
          <span>
            Também aparece em {mirrorFrom} ({relativeDayLabel(row.mirror.occurred_on, today).toLowerCase()}): &ldquo;
            {row.mirror.description || "sem descrição"}&rdquo;.
            {same && ` Vira uma transferência entre ${mirrorFrom} e ${importedName}, sem duplicar.`}
          </span>
        </p>
      )}

      {row.installment && (
        // Ex.: "Loja Fone - Parcela 2/3" na fatura = a parcela 2 do "Fone" lançado à mão.
        <p className="flex items-start gap-1.5 text-xs text-muted-foreground">
          <Link2 className="mt-px size-3.5 shrink-0" aria-hidden />
          <span>
            É a parcela {row.installment.installment_number}/{row.installment.installment_count} de &ldquo;
            {row.installment.description || "compra parcelada"}&rdquo;, que você lançou à mão.
            {same && " Fica conferida na fatura, sem duplicar."}
          </span>
        </p>
      )}

      {row.duplicate ? (
        <p className="text-xs text-muted-foreground">Já está no Kova: vai ser pulado.</p>
      ) : (
        <select
          aria-label={`Categoria de ${row.description || "lançamento sem descrição"}`}
          value={value ?? UNCLASSIFIED}
          onChange={(e) => onChange(e.target.value)}
          className={cn(field, "py-2")}
        >
          {row.mirror && <option value={SAME}>É o mesmo dinheiro (não duplicar)</option>}
          {row.installment && <option value={SAME}>É a parcela que já lancei (não duplicar)</option>}
          <option value={UNCLASSIFIED}>A classificar</option>
          {groups.map((g) => (
            <optgroup key={g.label} label={g.label}>
              {g.options.map((o) => (
                <option key={o.value} value={o.value}>
                  {o.label}
                </option>
              ))}
            </optgroup>
          ))}
          <option value={SKIP}>Não importar</option>
        </select>
      )}
    </li>
  )
}
