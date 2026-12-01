import Link from "next/link"

import { AccountIcon } from "@/components/account-icon"
import { Money } from "@/components/money"
import type { Account, Transaction } from "@/lib/api/types"
import { relativeDayLabel } from "@/lib/dates"
import { listed } from "@/lib/extrato"
import { installmentLabel } from "@/lib/installments"
import { describe } from "@/lib/transaction-look"
import { cn } from "@/lib/utils"

export function RecentList({
  transactions,
  accounts,
  today,
}: {
  transactions: Transaction[]
  accounts: Account[]
  today: string
}) {
  const items = listed(transactions)
  if (items.length === 0) return null
  const byId = new Map(accounts.map((a) => [a.id, a]))

  return (
    <section aria-labelledby="recent-title">
      <div className="mb-3 flex items-baseline justify-between">
        <h2 id="recent-title" className="font-display text-base font-medium">
          Últimos lançamentos
        </h2>
        <Link href="/extrato" className="text-sm text-primary underline-offset-4 hover:underline">
          Ver extrato
        </Link>
      </div>

      <ul className="divide-y divide-hairline rounded-xl ink-border border-border bg-card text-card-foreground">
        {items.slice(0, 6).map((t) => {
          const { look, category, title, where, cents } = describe(t, byId)
          const parcel = installmentLabel(t)

          return (
            <li key={t.id} className={cn("flex items-center gap-3 px-3.5 py-3", t.reversed && "opacity-60")}>
              <AccountIcon name={category?.icon} />
              <div className="min-w-0 flex-1">
                <p className={cn("truncate font-medium", t.reversed && "line-through")}>{title}</p>
                <p className="flex items-center gap-1 text-xs text-muted-foreground">
                  <look.icon className="size-3.5" aria-hidden />
                  {look.verb}
                  {where && <> · {where}</>}
                  {parcel && <> · {parcel}</>}
                  {t.reversed && <> · desfeito</>} · {relativeDayLabel(t.occurred_on, today)}
                </p>
              </div>
              <Money
                cents={cents}
                signed={look.sign === 1}
                className={cn(
                  "text-sm font-medium",
                  look.sign === 1 && !t.reversed && "text-money-in",
                  t.reversed && "line-through",
                )}
              />
            </li>
          )
        })}
      </ul>
    </section>
  )
}
