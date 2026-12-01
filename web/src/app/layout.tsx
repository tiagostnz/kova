import type { Metadata, Viewport } from "next"
import { Inter, Unbounded } from "next/font/google"

import { Suspense } from "react"

import { AppNav } from "@/components/app-shell/app-nav"
import { SpaceSwitcher } from "@/components/app-shell/space-switcher"
import { Logo } from "@/components/brand/logo"
import "./globals.css"

const inter = Inter({ variable: "--font-inter", subsets: ["latin"] })

// Fonte de destaque (números grandes e títulos): larga e arredondada, no clima ACID.
// A logo não usa fonte: é o desenho em public/brand/kova.svg.
const unbounded = Unbounded({ variable: "--font-unbounded", subsets: ["latin"] })

export const metadata: Metadata = {
  title: { default: "Kova", template: "%s · Kova" },
  description: "Quanto ainda dá pra gastar até o próximo pagamento.",
}

export const viewport: Viewport = {
  // Pinta a barra do Safari/iOS com a cor do fundo, no claro e no escuro.
  themeColor: [
    { media: "(prefers-color-scheme: light)", color: "#f5f2fc" },
    { media: "(prefers-color-scheme: dark)", color: "#140f26" },
  ],
  // Deixa o app ocupar a tela toda no iPhone; as margens seguras ficam por nossa conta.
  viewportFit: "cover",
}

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="pt-BR" className={`${inter.variable} ${unbounded.variable} h-full`}>
      <body className="min-h-full">
        {/* Lê a URL (rota ativa): em rota com parâmetro (/convite/...) ela só existe na hora do acesso. */}
        <Suspense fallback={null}>
          <AppNav />
        </Suspense>
        {/*
         * Celular: espaço embaixo pra barra de navegação (+ área segura do iPhone).
         * Desktop: espaço à esquerda pro trilho lateral.
         */}
        <main className="mx-auto w-full max-w-md px-5 pt-[max(1.5rem,env(safe-area-inset-top))] pb-[calc(6.5rem+env(safe-area-inset-bottom))] md:max-w-2xl md:pb-12 md:pl-28">
          {/* Logo no topo de todas as telas, com o espaço aberto (Meu / Casa) ao lado. */}
          <header className="mb-2 flex items-center justify-between gap-3">
            <Logo />
            <Suspense fallback={null}>
              <SpaceSwitcher />
            </Suspense>
          </header>
          {children}
        </main>
      </body>
    </html>
  )
}
