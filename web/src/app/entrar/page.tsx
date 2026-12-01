import { LogIn } from "lucide-react"
import type { Metadata } from "next"
import { redirect } from "next/navigation"
import { connection } from "next/server"

import { auth, devLoginEnabled, googleEnabled, signIn } from "@/auth"
import { safePath } from "@/lib/safe-path"

export const metadata: Metadata = { title: "Entrar" }

const button =
  "inline-flex w-full items-center justify-center gap-2 rounded-lg px-5 py-2.5 text-sm font-medium disabled:opacity-60"

export default async function EntrarPage(props: PageProps<"/entrar">) {
  await connection()
  const { volta, error } = await props.searchParams
  const redirectTo = safePath(volta)
  if ((await auth())?.subject) redirect(redirectTo)

  return (
    <section className="mx-auto mt-10 flex max-w-sm flex-col gap-6">
      <div>
        <h1 className="font-display text-2xl">Entrar no Kova</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Seu espaço pessoal é só seu. A Casa você divide com quem convidar.
        </p>
      </div>

      {error && (
        <p role="alert" className="rounded-lg ink-border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-destructive">
          Não deu pra entrar. Tente de novo.
        </p>
      )}

      {googleEnabled && (
        <form
          action={async () => {
            "use server"
            await signIn("google", { redirectTo })
          }}
        >
          <button type="submit" className={`${button} bg-cta text-cta-foreground`}>
            <LogIn className="size-4" aria-hidden />
            Entrar com Google
          </button>
        </form>
      )}

      {devLoginEnabled && (
        <form
          action={async (form: FormData) => {
            "use server"
            await signIn("dev", { name: String(form.get("name") ?? ""), redirectTo })
          }}
          className="flex flex-col gap-3 rounded-xl ink-border border-dashed border-border p-4"
        >
          <label className="flex flex-col gap-1.5 text-sm font-medium">
            Entrar como dev <span className="font-normal text-muted-foreground">(só no seu computador)</span>
            <input
              name="name"
              required
              maxLength={60}
              placeholder="Seu nome"
              autoComplete="off"
              className="w-full rounded-lg ink-border border-border bg-card px-3 py-2.5 text-sm text-card-foreground"
            />
          </label>
          <button type="submit" className={`${button} ink-border border-border bg-card text-card-foreground`}>
            Entrar
          </button>
        </form>
      )}

      {!googleEnabled && !devLoginEnabled && (
        <p className="text-sm text-muted-foreground">
          Nenhum jeito de entrar configurado. Ponha AUTH_GOOGLE_ID e AUTH_GOOGLE_SECRET no web/.env.local (ou, no seu
          computador, KOVA_DEV_LOGIN=1).
        </p>
      )}
    </section>
  )
}
