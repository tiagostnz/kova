"use client"

import { useEffect, useState } from "react"

import { splitBRL } from "@/lib/money"
import { cn } from "@/lib/utils"

/** Lê a duração do token --dur-slow (vira 0ms com prefers-reduced-motion). */
function slowDurationMs(): number {
  const raw = getComputedStyle(document.documentElement).getPropertyValue("--dur-slow").trim()
  const ms = Number.parseFloat(raw)
  return Number.isFinite(ms) ? ms : 0
}

const easeOut = (t: number) => 1 - Math.pow(1 - t, 3)

/**
 * O número grande do herói, contando de 0 até o valor quando a tela abre.
 * O leitor de tela recebe só o valor final, não cada quadro da animação.
 */
export function CountUpMoney({ cents, className }: { cents: number; className?: string }) {
  const [shown, setShown] = useState(cents)

  useEffect(() => {
    const duration = slowDurationMs()
    if (duration === 0) return // sem animação (ou pessoa pediu menos movimento)

    let frame = 0
    const start = performance.now()
    const tick = (now: number) => {
      const t = Math.min(1, (now - start) / duration)
      setShown(Math.round(cents * easeOut(t)))
      if (t < 1) frame = requestAnimationFrame(tick)
    }
    frame = requestAnimationFrame(tick)
    return () => cancelAnimationFrame(frame)
  }, [cents])

  const final = splitBRL(cents)
  const live = splitBRL(shown)

  return (
    <span className={cn("font-display tabular-nums", className)}>
      <span className="sr-only">
        {final.negative ? "menos " : ""}
        {final.currency} {final.integer},{final.decimal}
      </span>
      <span aria-hidden>
        {live.negative && "−"}
        <span className="mr-1 align-[0.35em] text-[0.45em]">{live.currency}</span>
        {live.integer}
        <span className="text-[0.6em]">,{live.decimal}</span>
      </span>
    </span>
  )
}
