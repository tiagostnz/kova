import { ChevronLeft, ChevronRight, FileUp, Inbox, PenLine } from "lucide-react"
import type { Metadata } from "next"
import Link from "next/link"

import { AccountIcon } from "@/components/account-icon"
import { RecategorizeControl } from "@/components/extrato/recategorize-control"
import { UndoControl } from "@/components/extrato/undo-control"
import { Money } from "@/components/money"
import type { Account, Transaction } from "@/lib/api/types"
import { getExtratoData } from "@/lib/data/extrato"
import { relativeDayLabel } from "@/lib/dates"
import {
  canUndo,
  counterpartOf,
  groupByDay,
  isPlanned,
  isUnclassified,
  listed,
  monthLabel,
  monthOf,
  monthTotals,
  shiftMonth,
} from "@/lib/extrato"
import { installmentLabel } from "@/lib/installments"
import { describe } from "@/lib/transaction-look"
import { cn } from "@/lib/utils"

export const metadata: Metadata = { title: "Extrato" }

const FILTER_UNCLASSIFIED = "classificar"

export default async function ExtratoPage(props: PageProps<"/extrato">) {
  const { mes, filtro } = await props.searchParams
  const data = await getExtratoData(mes)
  const byId = new Map(data.accounts.map((a) => [a.id, a]))

  const unclassified = data.transactions.filter((t) => isUnclassified(t, byId))
  const onlyUnclassified = filtro === FILTER_UNCLASSIFIED && unclassified.length > 0
  const shown = onlyUnclassified ? unclassified : listed(data.transactions)
  const totals = monthTotals(data.transactions, data.today)

  const href = (month: string, filter?: string) => {
    const q = new URLSearchParams()
    if (month !== monthOf(data.today)) q.set("mes", month)
    if (filter) q.set("filtro", filter)
    const s = q.toString()
    return s ? `/extrato?${s}` : "/extrato"
  }
  const prev = shiftMonth(data.month, -1)
  const next = shiftMonth(data.month, 1)

  return (
    <section className="mt-4 flex flex-col gap-6">
      <header className="flex flex-col gap-3">
        <h1 className="font-display text-2xl">Extrato</h1>
        <nav aria-label="Mês" className="flex items-center justify-between gap-2">
          <Link
            href={href(prev)}
            aria-label={`Mês anterior: ${monthLabel(prev)}`}
            className="flex size-9 items-center justify-center rounded-lg ink-border border-border bg-card"
          >
            <ChevronLeft className="size-4" aria-hidden />
          </Link>
          <p className="font-medium first-letter:uppercase" aria-live="polite">
            {monthLabel(data.month)}
          </p>
          <Link
            href={href(next)}
            aria-label={`Próximo mês: ${monthLabel(next)}`}
            className="flex size-9 items-center justify-center rounded-lg ink-border border-border bg-card"
          >
            <ChevronRight className="size-4" aria-hidden />
          </Link>
        </nav>
      </header>

      <dl className="grid grid-cols-2 gap-3">
        <div className="rounded-xl ink-border border-border bg-card p-4 text-card-foreground">
          <dt className="text-xs text-muted-foreground">Entrou</dt>
          <dd className="mt-1 font-display text-lg">
            <Money cents={totals.inCents} signed className="text-money-in" />
          </dd>
        </div>
        <div className="rounded-xl ink-border border-border bg-card p-4 text-card-foreground">
          <dt className="text-xs text-muted-foreground">Saiu</dt>
          <dd className="mt-1 font-display text-lg">
            <Money cents={-totals.outCents} />
          </dd>
        </div>
      </dl>
      {totals.plannedCents > 0 && (
        <p className="-mt-3 text-xs text-muted-foreground">
          Mais <Money cents={totals.plannedCents} /> em parcelas previstas, que ainda não caíram no cartão.
        </p>
      )}

      {data.mode === "api" && unclassified.length > 0 && (
        <Link
          href={onlyUnclassified ? href(data.month) : href(data.month, FILTER_UNCLASSIFIED)}
          className="flex items-center gap-3 rounded-xl ink-border border-border bg-highlight px-4 py-3 text-sm text-highlight-foreground"
        >
          <Inbox className="size-5 shrink-0" aria-hidden />
          <span className="flex-1">
            {onlyUnclassified
              ? "Mostrando só o que falta classificar"
              : `${unclassified.length} ${unclassified.length === 1 ? "lançamento" : "lançamentos"} pra classificar`}
          </span>
          <span className="font-medium underline-offset-4">{onlyUnclassified ? "Ver tudo" : "Classificar"}</span>
        </Link>
      )}

      {data.mode === "mock" && (
        <p className="text-xs text-muted-foreground">Dados de exemplo: pra reclassificar, ligue a API (KOVA_HOUSEHOLD_ID).</p>
      )}

      {shown.length === 0 ? (
        <div className="flex flex-col items-start gap-3 rounded-xl ink-border border-border bg-card p-5 text-card-foreground">
          <p className="font-medium">Nada em {monthLabel(data.month)}.</p>
          <Link href="/importar" className="inline-flex items-center gap-2 text-sm text-primary underline-offset-4 hover:underline">
            <FileUp className="size-4" aria-hidden />
            Importar um extrato
          </Link>
          <Link href="/lancar" className="inline-flex items-center gap-2 text-sm text-primary underline-offset-4 hover:underline">
            <PenLine className="size-4" aria-hidden />
            Lançar à mão
          </Link>
        </div>
      ) : (
        groupByDay(shown).map((group) => (
          <section key={group.day} aria-labelledby={`dia-${group.day}`}>
            <h2 id={`dia-${group.day}`} className="mb-2 text-xs font-medium tracking-wide text-muted-foreground uppercase">
              {relativeDayLabel(group.day, data.today)}
            </h2>
            <ul className="divide-y divide-hairline rounded-xl ink-border border-border bg-card text-card-foreground">
              {group.items.map((t) => (
                <ExtratoRow
                  key={t.id}
                  t={t}
                  byId={byId}
                  accounts={data.accounts}
                  editable={data.mode === "api"}
                  today={data.today}
                />
              ))}
            </ul>
          </section>
        ))
      )}
    </section>
  )
}

function ExtratoRow({
  t,
  byId,
  accounts,
  editable,
  today,
}: {
  t: Transaction
  byId: Map<string, Account>
  accounts: Account[]
  editable: boolean
  today: string
}) {
  const { look, category, title, where, cents } = describe(t, byId)
  const counterpart = editable ? counterpartOf(t) : null
  const parcel = installmentLabel(t)
  const planned = isPlanned(t, today)

  return (
    // Desfeito continua na lista (histórico), riscado e apagado; não entra nos totais.
    // Parcela prevista aparece mais clara: ainda não aconteceu.
    <li className={cn("flex items-start gap-3 px-3.5 py-3", (t.reversed || planned) && "opacity-60")}>
      <AccountIcon name={category?.icon} />
      <div className="min-w-0 flex-1">
        <div className="flex items-start justify-between gap-3">
          <p className={cn("line-clamp-2 font-medium break-words", t.reversed && "line-through")}>{title}</p>
          <Money
            cents={cents}
            signed={look.sign === 1}
            className={cn("text-sm font-medium", look.sign === 1 && !t.reversed && "text-money-in", t.reversed && "line-through")}
          />
        </div>
        <p className="mt-0.5 flex items-center gap-1 text-xs text-muted-foreground">
          <look.icon className="size-3.5" aria-hidden />
          {look.verb}
          {where && <> · {where}</>}
          {parcel && <> · {parcel}</>}
          {planned && <> · prevista</>}
          {t.mirror_account_id && (parcel ? <> · conferida na fatura</> : <> · nos dois extratos</>)}
          {t.reversed && <> · desfeito</>}
        </p>
        {editable && canUndo(t) && (
          <div className="mt-1.5">
            <UndoControl transactionId={t.id} planId={t.installment_plan_id} description={t.description} />
          </div>
        )}
        {counterpart && t.statement_account_id && (
          <div className="mt-2">
            <RecategorizeControl
              transactionId={t.id}
              description={t.description}
              currentAccountId={counterpart.accountId}
              statementAccountId={t.statement_account_id}
              statementCents={counterpart.statementCents}
              accounts={accounts}
              unclassified={isUnclassified(t, byId)}
            />
          </div>
        )}
      </div>
    </li>
  )
}
