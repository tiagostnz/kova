import { LogOut, Users } from "lucide-react"
import type { Metadata } from "next"

import { logout } from "@/app/casa/actions"
import { CreateCasaForm } from "@/components/casa/create-casa-form"
import { InviteButton } from "@/components/casa/invite-button"
import { PayDayForm } from "@/components/casa/pay-day-form"
import { ComingSoon } from "@/components/coming-soon"
import { apiGet } from "@/lib/api/client"
import type { Member } from "@/lib/api/types"
import { isMockMode, requireViewer, spaceLabel } from "@/lib/session"

export const metadata: Metadata = { title: "Espaços" }

const others = (n: number) => `${n} ${n === 1 ? "pessoa" : "pessoas"}`

const roleLabel = { admin: "administra", editor: "lança", viewer: "só vê" } as const

export default async function CasaPage() {
  if (isMockMode()) {
    return (
      <ComingSoon icon={Users} title="Espaços" description="Com os dados de exemplo (KOVA_MOCK=1) não tem login nem Casa." />
    )
  }
  const { space, spaces, name } = await requireViewer()
  const shared = space.kind === "shared"
  const members = shared ? await apiGet<Member[]>(`/households/${space.id}/members`) : []
  const isAdmin = space.role === "admin"

  return (
    <section className="mt-4 flex flex-col gap-6">
      <div>
        <h1 className="font-display text-2xl">{spaceLabel(space)}</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          {!shared
            ? "Seu espaço pessoal. Só você vê o que está aqui, mesmo quem divide uma Casa com você."
            : members.length > 1
              ? `Casa dividida com ${others(members.length - 1)}. Ninguém daqui vê o seu espaço pessoal.`
              : "Por enquanto só você. Convide quem mora junto: ninguém daqui vê o seu espaço pessoal."}
        </p>
      </div>

      {/* key: trocar de espaço recomeça o campo com o dia do espaço novo. */}
      {isAdmin && <PayDayForm key={space.id} current={space.pay_day} />}

      {shared && (
        <div className="flex flex-col gap-3">
          <h2 className="font-display text-base font-medium">Quem é da Casa</h2>
          <ul className="divide-y divide-hairline rounded-xl ink-border border-border bg-card text-card-foreground">
            {members.map((m) => (
              <li key={m.id} className="flex items-center justify-between gap-3 px-3.5 py-3 text-sm">
                <span className="font-medium">
                  {m.name}
                  {m.is_me && <span className="font-normal text-muted-foreground"> (você)</span>}
                </span>
                <span className="text-xs text-muted-foreground">{roleLabel[m.role]}</span>
              </li>
            ))}
          </ul>
          {isAdmin && <InviteButton />}
        </div>
      )}

      <CreateCasaForm hasCasa={spaces.some((s) => s.kind === "shared")} />

      <form action={logout} className="ink-border-t border-border pt-4">
        <p className="mb-2 text-xs text-muted-foreground">Entrou como {name}.</p>
        <button type="submit" className="inline-flex items-center gap-2 text-sm text-primary underline-offset-4 hover:underline">
          <LogOut className="size-4" aria-hidden />
          Sair
        </button>
      </form>
    </section>
  )
}
