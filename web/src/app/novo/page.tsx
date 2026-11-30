import { ChevronRight, FileUp, PenLine } from "lucide-react"
import type { Metadata } from "next"
import Link from "next/link"

export const metadata: Metadata = { title: "Adicionar" }

export default function NovoPage() {
  return (
    <section className="mt-4 flex flex-col gap-5">
      <div>
        <h1 className="font-display text-2xl">Adicionar</h1>
        <p className="mt-1 text-sm text-muted-foreground">Registrar o que entrou, saiu ou foi pra uma caixinha.</p>
      </div>

      <ul className="flex flex-col gap-3">
        <li>
          <Link
            href="/importar"
            className="flex items-center gap-3 rounded-xl ink-border border-border bg-card p-4 text-card-foreground hover:bg-accent"
          >
            <span className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-highlight text-highlight-foreground">
              <FileUp className="size-5" aria-hidden />
            </span>
            <span className="min-w-0 flex-1">
              <span className="block font-medium">Importar extrato</span>
              <span className="block text-sm text-muted-foreground">CSV da conta ou da fatura do Nubank</span>
            </span>
            <ChevronRight className="size-4 text-muted-foreground" aria-hidden />
          </Link>
        </li>
        <li>
          <Link
            href="/lancar"
            className="flex items-center gap-3 rounded-xl ink-border border-border bg-card p-4 text-card-foreground hover:bg-accent"
          >
            <span className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-highlight text-highlight-foreground">
              <PenLine className="size-5" aria-hidden />
            </span>
            <span className="min-w-0 flex-1">
              <span className="block font-medium">Lançar à mão</span>
              <span className="block text-sm text-muted-foreground">Saiu, entrou, guardei ou transferi</span>
            </span>
            <ChevronRight className="size-4 text-muted-foreground" aria-hidden />
          </Link>
        </li>
      </ul>
    </section>
  )
}
