import { ArrowDownLeft, ArrowLeftRight, ArrowUpRight, PiggyBank, type LucideIcon } from "lucide-react"
import Link from "next/link"

import { AccountIcon } from "@/components/account-icon"
import { Money } from "@/components/money"
import type { Account, Transaction } from "@/lib/api/types"
import { relativeDayLabel } from "@/lib/dates"
import { cn } from "@/lib/utils"

type Look = { verb: string; icon: LucideIcon; sign: 1 | -1 | 0 }

/**
 * Como cada lançamento aparece. Nunca depende só de cor (daltonismo):
 * sempre tem ícone + palavra ("Entrou", "Saiu", "Guardou") + sinal no valor.
 */
function lookOf(t: Transaction): Look {
  if (t.type === "income") return { verb: "Entrou", icon: ArrowDownLeft, sign: 1 }
  if (t.type === "expense") return { verb: "Saiu", icon: ArrowUpRight, sign: -1 }
  if (t.to_savings) return { verb: "Guardou", icon: PiggyBank, sign: 0 }
  return { verb: "Transferiu", icon: ArrowLeftRight, sign: 0 }
}

export function RecentList({
  transactions,
  accounts,
  today,
}: {
  transactions: Transaction[]
  accounts: Account[]
  today: string
}) {
  if (transactions.length === 0) return null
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
        {transactions.slice(0, 6).map((t) => {
          const look = lookOf(t)
          const from = byId.get(t.from_account_id)
          const to = byId.get(t.to_account_id)
          // A "categoria" que dá o ícone: de onde veio (entrada) ou pra onde foi (saída/caixinha).
          const category = t.type === "income" ? from : to
          const title = t.description || (look.verb === "Guardou" ? `Caixinha ${to?.name ?? ""}` : category?.name)
          const where = t.type === "income" ? to?.name : from?.name

          return (
            <li key={t.id} className="flex items-center gap-3 px-3.5 py-3">
              <AccountIcon name={category?.icon} />
              <div className="min-w-0 flex-1">
                <p className="truncate font-medium">{title}</p>
                <p className="flex items-center gap-1 text-xs text-muted-foreground">
                  <look.icon className="size-3.5" aria-hidden />
                  {look.verb}
                  {where && <> · {where}</>} · {relativeDayLabel(t.occurred_on, today)}
                </p>
              </div>
              <Money
                cents={look.sign === -1 ? -t.amount_cents : t.amount_cents}
                signed={look.sign === 1}
                className={cn("text-sm font-medium", look.sign === 1 && "text-money-in")}
              />
            </li>
          )
        })}
      </ul>
    </section>
  )
}
