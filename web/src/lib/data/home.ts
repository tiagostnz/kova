// Tudo que a tela inicial precisa, num lugar só.
//
// De onde vêm os dados:
// - normalmente: da API em Go, do espaço aberto (o pessoal ou uma Casa);
// - com KOVA_MOCK=1 no web/.env.local: dos dados falsos (mock.ts), pra mexer no
//   visual sem login, banco nem API.
// Se a API cair, a tela mostra erro. Nunca troca em silêncio pro falso: número errado
// de dinheiro é pior que tela de erro.

import "server-only"

import { connection } from "next/server"

import { apiGet } from "@/lib/api/client"
import type { Account, Household, Transaction, UpcomingInstallment } from "@/lib/api/types"
import { todayISO } from "@/lib/dates"
import { computeHero, type Hero } from "@/lib/hero"
import { isMockMode, requireViewer } from "@/lib/session"
import { mockAccounts, mockHousehold, mockTransactions, mockUpcoming } from "./mock"

export type HomeData = {
  userName: string
  today: string
  hero: Hero
  accounts: Account[]
  savings: Account[]
  recent: Transaction[]
}

/**
 * Estados forçados pela URL (?estado=...), só em desenvolvimento.
 * Servem pra desenhar cada estado da tela sem precisar quebrar nada:
 *   /?estado=carregando   segura a resposta 3s (mostra o skeleton)
 *   /?estado=vazio        conta nova, sem nada cadastrado
 *   /?estado=erro         a busca falha (mostra a tela de erro)
 *   /?estado=negativo     o cartão passou do saldo
 *   /?estado=sem-pagamento  dia do pagamento não configurado
 * Funcionam por cima dos dados de verdade ou dos falsos.
 */
export type DevState = "carregando" | "vazio" | "erro" | "negativo" | "sem-pagamento"

/** Quantos lançamentos a tela inicial mostra. */
const RECENT_LIMIT = 6

type Source = {
  household: Household
  accounts: Account[]
  recent: Transaction[]
  /** Parcelas previstas: o herói desconta as que caem até o pagamento. */
  upcoming: UpcomingInstallment[]
}

async function fromApi(household: Household): Promise<Source> {
  const base = `/households/${encodeURIComponent(household.id)}`
  // As buscas são independentes: em paralelo, a tela espera só a mais lenta.
  const [accounts, recent, upcoming] = await Promise.all([
    apiGet<Account[]>(`${base}/accounts`),
    apiGet<Transaction[]>(`${base}/transactions/recent?limit=${RECENT_LIMIT}`),
    apiGet<UpcomingInstallment[]>(`${base}/installments/upcoming`),
  ])
  return { household, accounts, recent, upcoming }
}

function fromMock(today: string): Source {
  return {
    household: mockHousehold,
    accounts: mockAccounts,
    recent: mockTransactions(today),
    upcoming: mockUpcoming(today),
  }
}

export async function getHomeData(devState?: DevState): Promise<HomeData> {
  // Dados de finanças são por pessoa e por dia: nunca pré-renderizar no build.
  // Sem isso o Next 16 reclama do new Date() de "hoje".
  await connection()
  const today = todayISO()
  const state = process.env.NODE_ENV === "production" ? undefined : devState

  if (state === "carregando") await new Promise((r) => setTimeout(r, 3000))
  if (state === "erro") throw new Error("Falha simulada ao buscar os dados da casa")

  const viewer = isMockMode() ? null : await requireViewer()
  const source = viewer ? await fromApi(viewer.space) : fromMock(today)

  let { accounts, recent, upcoming } = source
  let payDay = source.household.pay_day

  if (state === "vazio") {
    accounts = []
    recent = []
    upcoming = []
  }
  if (state === "negativo") {
    // A fatura passa R$ 300 do que tem nas contas, seja qual for o saldo de verdade.
    const spendable = accounts
      .filter((a) => a.kind === "asset" && !a.is_savings)
      .reduce((sum, a) => sum + a.balance_cents, 0)
    let first = true
    accounts = accounts.map((a) => {
      if (a.kind !== "liability") return a
      const balance = first ? -(spendable + 30000) : 0
      first = false
      return { ...a, balance_cents: balance }
    })
  }
  if (state === "sem-pagamento") payDay = null

  return {
    // Nos dados falsos não tem login: o nome é o do exemplo.
    userName: viewer?.firstName ?? "Tiago",
    today,
    hero: computeHero(accounts, payDay, today, upcoming),
    accounts,
    savings: accounts.filter((a) => a.is_savings),
    recent,
  }
}
