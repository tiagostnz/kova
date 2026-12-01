import { CalendarClock, Info } from "lucide-react"

import { CountUpMoney } from "@/components/count-up"
import { Money } from "@/components/money"
import { ProgressBar } from "@/components/progress-bar"
import { parseISO } from "@/lib/dates"
import type { Hero } from "@/lib/hero"

/** O herói: "quanto ainda dá pra gastar até o próximo pagamento". */
export function HeroCard({ hero, today }: { hero: Hero; today: string }) {
  const payDay = hero.nextPayday ? parseISO(hero.nextPayday).d : null
  const todayDay = parseISO(today).d

  return (
    <section aria-labelledby="hero-label" className="flex flex-col">
      <p id="hero-label" className="text-sm text-muted-foreground">
        {hero.status === "ok" && <>Dá pra gastar até dia {payDay}</>}
        {hero.status === "negative" && <>Até dia {payDay}, o cartão passa do seu saldo em</>}
        {hero.status === "no_payday" && <>Seu dinheiro do dia a dia</>}
      </p>

      <CountUpMoney
        cents={Math.abs(hero.availableCents)}
        className="mt-2 text-[2.6rem] leading-none font-medium tracking-[-0.04em]"
      />

      {/* Selo abaixo do número: muda conforme o estado, sempre com ícone + texto. */}
      {hero.status === "ok" && (
        <p className="mt-3 self-start rounded-lg border-[1.5px] border-chip-border bg-chip px-2.5 py-1 text-xs font-medium text-chip-foreground">
          <Money cents={hero.perDayCents} /> por dia · {hero.daysLeft} {hero.daysLeft === 1 ? "dia" : "dias"}
        </p>
      )}
      {hero.status === "negative" && (
        <p className="mt-3 flex items-center gap-1.5 self-start rounded-lg border-[1.5px] border-chip-border bg-chip px-2.5 py-1 text-xs font-medium text-chip-foreground">
          <Info className="size-3.5" aria-hidden />
          Hora de segurar os gastos
        </p>
      )}
      {hero.status === "no_payday" && (
        <p className="mt-3 flex items-center gap-1.5 text-xs text-muted-foreground">
          <CalendarClock className="size-3.5" aria-hidden />
          Defina o dia do pagamento pra ver quanto dá por dia.
        </p>
      )}

      {hero.status !== "no_payday" && (
        <div className="mt-6">
          <ProgressBar value={hero.cycleProgress} label="Quanto do mês, até o pagamento, já passou" />
          <div className="mt-1.5 flex justify-between text-[11px] text-muted-foreground">
            <span>hoje, dia {todayDay}</span>
            <span>pagamento dia {payDay}</span>
          </div>
        </div>
      )}

      {hero.status === "ok" && (hero.owedOnCardsCents > 0 || hero.installmentsInCycleCents > 0) && (
        <p className="mt-3 text-xs text-muted-foreground">
          Já descontando{" "}
          {hero.owedOnCardsCents > 0 && (
            <>
              <Money cents={hero.owedOnCardsCents} /> da fatura do cartão
            </>
          )}
          {hero.owedOnCardsCents > 0 && hero.installmentsInCycleCents > 0 && " e "}
          {hero.installmentsInCycleCents > 0 && (
            <>
              <Money cents={hero.installmentsInCycleCents} /> de parcelas até dia {payDay}
            </>
          )}
          .
        </p>
      )}
      {hero.committedLaterCents > 0 && (
        <p className="mt-1 text-xs text-muted-foreground">
          Comprometido nos próximos meses: <Money cents={hero.committedLaterCents} /> em parcelas.
        </p>
      )}
    </section>
  )
}
