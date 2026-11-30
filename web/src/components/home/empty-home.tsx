import { Wallet } from "lucide-react"
import Link from "next/link"

/** Conta nova, sem nada cadastrado: um convite, não um pedido de desculpas. */
export function EmptyHome({ userName }: { userName: string }) {
  return (
    <section className="flex flex-col items-start gap-4 rounded-2xl ink-border border-border bg-card p-6 text-card-foreground">
      <span className="flex size-12 items-center justify-center rounded-xl ink-border border-border bg-highlight text-highlight-foreground">
        <Wallet className="size-6" aria-hidden />
      </span>
      <div>
        <h2 className="font-display text-2xl">Bora começar, {userName}</h2>
        <p className="mt-1 text-sm text-muted-foreground">
          Cadastre onde seu dinheiro fica, como Nubank ou carteira, ou importe o extrato do banco.
        </p>
      </div>
      <div className="flex flex-wrap gap-2">
        <Link
          href="/novo"
          className="rounded-lg ink-border border-border bg-cta px-4 py-2 text-sm font-medium text-cta-foreground"
        >
          Cadastrar conta
        </Link>
        <Link href="/importar" className="rounded-lg ink-border border-border px-4 py-2 text-sm font-medium">
          Importar extrato
        </Link>
      </div>
    </section>
  )
}
