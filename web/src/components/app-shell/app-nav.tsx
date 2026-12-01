"use client"

import { House, MessageCircle, PiggyBank, Plus, ReceiptText, type LucideIcon } from "lucide-react"
import Link from "next/link"
import { usePathname } from "next/navigation"

import { cn } from "@/lib/utils"

type Item = { href: "/" | "/extrato" | "/novo" | "/caixinhas" | "/assistente"; label: string; icon: LucideIcon }

const items: Item[] = [
  { href: "/", label: "Início", icon: House },
  { href: "/extrato", label: "Extrato", icon: ReceiptText },
  { href: "/novo", label: "Adicionar", icon: Plus }, // botão do meio, destacado
  { href: "/caixinhas", label: "Caixinhas", icon: PiggyBank },
  { href: "/assistente", label: "Assistente", icon: MessageCircle },
]

/**
 * Navegação principal.
 * Celular: barra fixa embaixo, no alcance do polegar.
 * Desktop (md+): trilho fixo na lateral esquerda.
 */
export function AppNav() {
  const pathname = usePathname()
  // Antes de entrar não tem pra onde navegar.
  if (pathname.startsWith("/entrar")) return null

  return (
    <nav
      aria-label="Navegação principal"
      className={cn(
        "fixed inset-x-0 bottom-0 z-40 ink-border-t border-border bg-background",
        "pb-[env(safe-area-inset-bottom)]",
        "md:inset-y-0 md:right-auto md:w-24 md:border-t-0 md:ink-border-r md:pb-0",
      )}
    >
      <ul className="mx-auto flex max-w-md items-center justify-around px-2 py-2 md:h-full md:flex-col md:justify-center md:gap-4">
        {items.map(({ href, label, icon: Icon }) => {
          // /importar e /lancar são caminhos do "Adicionar": o botão do meio continua aceso lá.
          const active =
            href === "/" ? pathname === "/" : pathname.startsWith(href) || (href === "/novo" && (pathname.startsWith("/importar") || pathname.startsWith("/lancar")))
          const isAdd = href === "/novo"

          return (
            <li key={href}>
              <Link
                href={href}
                aria-current={active ? "page" : undefined}
                className={cn(
                  "flex min-w-14 flex-col items-center gap-1 rounded-lg px-2 py-1 text-[11px] font-medium",
                  "transition-colors duration-[var(--dur-fast)]",
                  "focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring",
                  active ? "text-foreground" : "text-muted-foreground hover:text-foreground",
                )}
              >
                {isAdd ? (
                  <span className="flex size-11 items-center justify-center rounded-2xl bg-cta text-cta-foreground">
                    <Icon className="size-5" aria-hidden />
                  </span>
                ) : (
                  <span
                    className={cn(
                      "flex h-7 w-12 items-center justify-center rounded-full transition-colors duration-[var(--dur-fast)]",
                      active && "bg-highlight text-highlight-foreground",
                    )}
                  >
                    <Icon className="size-5" aria-hidden />
                  </span>
                )}
                {/* O botão do meio só tem ícone na tela, mas o leitor de tela lê o nome. */}
                <span className={isAdd ? "sr-only" : undefined}>{label}</span>
              </Link>
            </li>
          )
        })}
      </ul>
    </nav>
  )
}
