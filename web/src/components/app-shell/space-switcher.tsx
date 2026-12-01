// "Meu / Casa" no topo: qual espaço está aberto. Cada botão é um formulário que
// chama a Server Action (funciona até sem JavaScript). Some quando não tem login
// (tela de entrar, dados de exemplo).

import { Settings2 } from "lucide-react"
import Link from "next/link"

import { switchSpace } from "@/app/casa/actions"
import { getViewer, spaceLabel } from "@/lib/session"
import { cn } from "@/lib/utils"

export async function SpaceSwitcher() {
  const viewer = await getViewer()
  if (!viewer) return null

  return (
    <div className="flex items-center gap-2">
      <nav aria-label="Espaço" className="flex min-w-0 gap-1 rounded-xl ink-border border-border bg-card p-1">
        {viewer.spaces.map((s) => {
          const active = s.id === viewer.space.id
          return (
            <form key={s.id} action={switchSpace.bind(null, s.id)} className="min-w-0">
              <button
                type="submit"
                aria-current={active ? "true" : undefined}
                className={cn(
                  "max-w-32 truncate rounded-lg px-3 py-1 text-xs font-medium text-muted-foreground",
                  active && "bg-cta text-cta-foreground",
                )}
              >
                {spaceLabel(s)}
              </button>
            </form>
          )
        })}
      </nav>
      <Link
        href="/casa"
        aria-label="Espaços, Casa e convites"
        className="flex size-8 shrink-0 items-center justify-center rounded-lg ink-border border-border bg-card text-muted-foreground hover:text-foreground"
      >
        <Settings2 className="size-4" aria-hidden />
      </Link>
    </div>
  )
}
