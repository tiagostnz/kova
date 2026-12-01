// Login (Auth.js). Quem a pessoa é fica aqui, no Next; o que ela pode ver é decidido
// pela API (cada espaço só abre pra quem é membro).
//
// - Google: liga quando AUTH_GOOGLE_ID e AUTH_GOOGLE_SECRET estão no .env.local.
// - "Entrar como dev": só em desenvolvimento e só com KOVA_DEV_LOGIN=1. Entra com um
//   nome, sem senha, pra testar sem o Google. Nunca existe no build de produção.
//
// A sessão é um JWT criptografado num cookie HttpOnly (sem tabela de sessão). Nele
// vai o "subject": o id da pessoa no provedor ("google:1234" ou "dev:tiago"), que é
// o que o servidor do Next põe no token pra API (lib/api/raw.ts).

import NextAuth from "next-auth"
import Credentials from "next-auth/providers/credentials"
import Google from "next-auth/providers/google"

import { jsonInit, requestAs } from "@/lib/api/raw"

declare module "next-auth" {
  interface Session {
    subject?: string
  }
}

declare module "@auth/core/jwt" {
  interface JWT {
    subject?: string
  }
}

export const googleEnabled = Boolean(process.env.AUTH_GOOGLE_ID && process.env.AUTH_GOOGLE_SECRET)
export const devLoginEnabled = process.env.NODE_ENV !== "production" && process.env.KOVA_DEV_LOGIN === "1"

/** "Tiago Borges" vira "tiago-borges": o mesmo nome entra sempre na mesma pessoa. */
function slug(name: string): string {
  return name
    .normalize("NFD")
    .replace(/[̀-ͯ]/g, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "")
}

export const { handlers, auth, signIn, signOut } = NextAuth({
  providers: [
    ...(googleEnabled ? [Google] : []),
    ...(devLoginEnabled
      ? [
          Credentials({
            id: "dev",
            name: "Dev",
            credentials: { name: { label: "Nome" } },
            authorize(input) {
              const name = String(input?.name ?? "").trim().slice(0, 60)
              const id = slug(name)
              return id ? { id: `dev:${id}`, name } : null
            },
          }),
        ]
      : []),
  ],
  session: { strategy: "jwt", maxAge: 30 * 24 * 60 * 60 },
  pages: { signIn: "/entrar", error: "/entrar" },
  callbacks: {
    async jwt({ token, account, user, trigger }) {
      if (trigger === "signIn" && account) {
        const subject = account.provider === "google" ? `google:${account.providerAccountId}` : String(user.id)
        // Primeiro login cria a pessoa e o espaço pessoal; os outros atualizam nome e
        // e-mail. Se a API estiver fora, o login falha (melhor do que entrar quebrado).
        await requestAs(subject, "/me", jsonInit("POST", { name: user.name ?? "Você", email: user.email ?? null }))
        token.subject = subject
      }
      return token
    },
    session({ session, token }) {
      session.subject = token.subject
      return session
    },
  },
})
