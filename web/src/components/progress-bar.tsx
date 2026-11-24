import { cn } from "@/lib/utils"

type Props = {
  /** 0..1 */
  value: number
  /** O que a barra significa, pro leitor de tela (ex.: "Meta da caixinha Viagem"). */
  label: string
  className?: string
}

/** Barra com contorno "de caderno" que enche ao aparecer. */
export function ProgressBar({ value, label, className }: Props) {
  const pct = Math.round(Math.min(1, Math.max(0, value)) * 100)
  return (
    <div
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={pct}
      className={cn("h-2 overflow-hidden rounded-full bg-progress-track", className)}
    >
      <div className="animate-fill h-full rounded-full bg-progress" style={{ width: `${pct}%` }} />
    </div>
  )
}
