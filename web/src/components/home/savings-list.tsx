import Link from "next/link"

import { AccountIcon } from "@/components/account-icon"
import { Money } from "@/components/money"
import { ProgressBar } from "@/components/progress-bar"
import type { Account } from "@/lib/api/types"

/** Caixinhas na tela inicial: as três primeiras, com quanto já foi guardado. */
export function SavingsList({ savings }: { savings: Account[] }) {
  if (savings.length === 0) return null

  return (
    <section aria-labelledby="savings-title">
      <div className="mb-3 flex items-baseline justify-between">
        <h2 id="savings-title" className="font-display text-base font-medium">
          Caixinhas
        </h2>
        <Link href="/caixinhas" className="text-sm text-primary underline-offset-4 hover:underline">
          Ver todas
        </Link>
      </div>

      <ul className="flex flex-col gap-3">
        {savings.slice(0, 3).map((s) => {
          const goal = s.goal_cents ?? 0
          const progress = goal > 0 ? s.balance_cents / goal : 0
          return (
            <li key={s.id} className="rounded-xl ink-border border-border bg-card p-3.5 text-card-foreground">
              <div className="flex items-center justify-between gap-3">
                <span className="flex items-center gap-2.5 font-medium">
                  <AccountIcon name={s.icon ?? "piggy"} className="size-8 rounded-md" />
                  {s.name}
                </span>
                {goal > 0 && <span className="text-sm text-primary tabular-nums">{Math.round(progress * 100)}%</span>}
              </div>
              {goal > 0 && (
                <>
                  <ProgressBar value={progress} label={`Meta da caixinha ${s.name}`} className="mt-2.5" />
                  <p className="mt-1.5 text-xs text-muted-foreground">
                    <Money cents={s.balance_cents} /> de <Money cents={goal} />
                  </p>
                </>
              )}
            </li>
          )
        })}
      </ul>
    </section>
  )
}
