import type { LucideIcon } from "lucide-react"

/** Tela provisória das abas que ainda não existem. */
export function ComingSoon({ title, description, icon: Icon }: { title: string; description: string; icon: LucideIcon }) {
  return (
    <section className="flex min-h-[60vh] flex-col items-center justify-center gap-3 text-center">
      <span className="flex size-14 items-center justify-center rounded-2xl ink-border border-border bg-highlight text-highlight-foreground">
        <Icon className="size-6" aria-hidden />
      </span>
      <h1 className="font-display text-2xl">{title}</h1>
      <p className="max-w-xs text-sm text-muted-foreground">{description}</p>
    </section>
  )
}
