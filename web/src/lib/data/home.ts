// Tudo que a tela inicial precisa, num lugar só.
// Hoje vem dos dados falsos; no passo 6 vira chamada pra API em Go.

import "server-only"

import { connection } from "next/server"

import type { Account, Transaction } from "@/lib/api/types"
import { todayISO } from "@/lib/dates"
import { computeHero, type Hero } from "@/lib/hero"
import { mockAccounts, mockHousehold, mockTransactions } from "./mock"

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
 */
export type DevState = "carregando" | "vazio" | "erro" | "negativo" | "sem-pagamento"

export async function getHomeData(devState?: DevState): Promise<HomeData> {
  // Dados de finanças são por pessoa e por dia: nunca pré-renderizar no build.
  // Sem isso o Next 16 reclama do new Date() de "hoje".
  await connection()
  const today = todayISO()
  const state = process.env.NODE_ENV === "production" ? undefined : devState

  if (state === "carregando") await new Promise((r) => setTimeout(r, 3000))
  if (state === "erro") throw new Error("Falha simulada ao buscar os dados da casa")

  let accounts = mockAccounts
  let recent = mockTransactions(today)
  let payDay = mockHousehold.pay_day

  if (state === "vazio") {
    accounts = []
    recent = []
  }
  if (state === "negativo") {
    accounts = accounts.map((a) => (a.kind === "liability" ? { ...a, balance_cents: -280000 } : a))
  }
  if (state === "sem-pagamento") payDay = null

  return {
    userName: "Tiago",
    today,
    hero: computeHero(accounts, payDay, today),
    accounts,
    savings: accounts.filter((a) => a.is_savings),
    recent,
  }
}
