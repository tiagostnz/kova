// Formatos devolvidos pela API em Go (api/internal/httpapi/handlers.go).
// Mantenha os dois lados iguais: o passo 6 troca os dados falsos por fetch.

export type AccountKind = "asset" | "liability" | "income" | "expense" | "equity"

export type Household = {
  id: string
  name: string
  pay_day: number | null
}

export type Account = {
  id: string
  name: string
  kind: AccountKind
  is_savings: boolean
  /** Chave do ícone ("food", "plane"...), desenhado por web/src/lib/icons.ts. */
  icon: string | null
  goal_cents: number | null
  balance_cents: number
}

/** "other" = lançamento com mais de 2 linhas (ex.: importação com taxa). */
export type TransactionType = "income" | "expense" | "transfer" | "other"

export type Transaction = {
  id: string
  occurred_on: string // AAAA-MM-DD
  description: string
  type: TransactionType
  amount_cents: number
  from_account_id: string
  to_account_id: string
  to_savings: boolean // true = "guardei"
  source: "manual" | "import" | "pluggy" | "demo"
}
