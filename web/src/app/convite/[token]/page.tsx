import { Home } from "lucide-react"
import type { Metadata } from "next"
import { redirect } from "next/navigation"

import { previewInvite } from "@/app/casa/actions"
import { auth } from "@/auth"
import { AcceptInvite } from "@/components/casa/accept-invite"

export const metadata: Metadata = { title: "Convite" }

// O link que a pessoa recebeu: /convite/<código>. Sem login, entra primeiro e volta
// pra cá. O código só vai pra API no corpo da requisição.
export default async function ConvitePage(props: PageProps<"/convite/[token]">) {
  const { token } = await props.params
  if (!(await auth())?.subject) redirect(`/entrar?volta=${encodeURIComponent(`/convite/${token}`)}`)

  const res = await previewInvite(token)
  return (
    <section className="mx-auto mt-10 flex max-w-sm flex-col items-start gap-4">
      <span className="flex size-12 items-center justify-center rounded-xl bg-highlight text-highlight-foreground">
        <Home className="size-6" aria-hidden />
      </span>
      {res.ok ? (
        <>
          <div>
            <h1 className="font-display text-2xl">{res.data.household_name}</h1>
            <p className="mt-1 text-sm text-muted-foreground">
              {res.data.invited_by ? `${res.data.invited_by} te chamou pra dividir` : "Você foi chamado pra dividir"} as despesas
              dessa Casa. Seu espaço pessoal continua só seu: ninguém da Casa vê.
            </p>
          </div>
          <AcceptInvite token={token} />
        </>
      ) : (
        <>
          <h1 className="font-display text-2xl">Convite</h1>
          <p role="alert" className="text-sm text-muted-foreground first-letter:uppercase">
            {res.message}
          </p>
        </>
      )}
    </section>
  )
}
