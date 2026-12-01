// Datas de lançamento são dias do calendário ("AAAA-MM-DD"), sem hora nem fuso.
// Trabalhar com a string evita o clássico bug do new Date("2026-11-24") virar
// dia 23 às 21h em Brasília.

export const TIME_ZONE = "America/Sao_Paulo"

/** Hoje no fuso do Brasil, como "AAAA-MM-DD". */
export function todayISO(now: Date = new Date()): string {
  // en-CA formata como AAAA-MM-DD.
  return new Intl.DateTimeFormat("en-CA", { timeZone: TIME_ZONE }).format(now)
}

type Ymd = { y: number; m: number; d: number } // m = 1..12

export function parseISO(iso: string): Ymd {
  const [y, m, d] = iso.split("-").map(Number)
  return { y, m, d }
}

export function toISO({ y, m, d }: Ymd): string {
  return `${y}-${String(m).padStart(2, "0")}-${String(d).padStart(2, "0")}`
}

export function daysInMonth(y: number, m: number): number {
  return new Date(Date.UTC(y, m, 0)).getUTCDate()
}

/** Quantos dias de `from` até `to` (pode ser negativo). */
export function daysBetween(from: string, to: string): number {
  const a = parseISO(from)
  const b = parseISO(to)
  return Math.round((Date.UTC(b.y, b.m - 1, b.d) - Date.UTC(a.y, a.m - 1, a.d)) / 86_400_000)
}

export function addDays(iso: string, days: number): string {
  const { y, m, d } = parseISO(iso)
  const dt = new Date(Date.UTC(y, m - 1, d + days))
  return toISO({ y: dt.getUTCFullYear(), m: dt.getUTCMonth() + 1, d: dt.getUTCDate() })
}

const shortDate = new Intl.DateTimeFormat("pt-BR", { day: "numeric", month: "short", timeZone: "UTC" })

/** "Hoje", "Ontem", "Amanhã" (parcela prevista) ou "21 de nov." */
export function relativeDayLabel(iso: string, today: string): string {
  const diff = daysBetween(iso, today)
  if (diff === 0) return "Hoje"
  if (diff === 1) return "Ontem"
  if (diff === -1) return "Amanhã"
  const { y, m, d } = parseISO(iso)
  return shortDate.format(new Date(Date.UTC(y, m - 1, d)))
}
