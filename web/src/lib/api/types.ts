// Formatos devolvidos pela API em Go (api/internal/httpapi/handlers.go).
// Mantenha os dois lados iguais: quem busca é web/src/lib/api/client.ts.

export type AccountKind = "asset" | "liability" | "income" | "expense" | "equity"

export type Household = {
  id: string
  name: string
  pay_day: number | null
}

/**
 * Um espaço: o pessoal ("personal", só seu) ou uma Casa ("shared", com outras pessoas).
 * As rotas /households/{id}/... valem pros dois.
 */
export type Space = Household & {
  kind: "personal" | "shared"
  role: "admin" | "editor" | "viewer"
}

/** GET /me: quem está logado e os espaços dela (o pessoal primeiro). */
export type Me = {
  id: string
  name: string
  email: string | null
  spaces: Space[]
}

/** Quem é da Casa. Só o nome: o e-mail de um não aparece pros outros. */
export type Member = {
  id: string
  name: string
  role: Space["role"]
  is_me: boolean
}

export type Invite = {
  /** Vai no link /convite/<token>. Só aparece na criação. */
  token: string
  expires_at: string
}

export type InvitePreview = {
  household_id: string
  household_name: string
  invited_by: string | null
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
  /** Conta criada pelo sistema ("unclassified_expense" = A classificar). Null nas da pessoa. */
  system_key: "unclassified_expense" | "unclassified_income" | null
}

/**
 * "refund" = estorno (o dinheiro volta de uma categoria de gasto; vem de importação).
 * "opening" = saldo inicial (o que já tinha, ou a dívida que já existia, quando a conta entrou).
 * "reversal" = estorno de um lançamento à mão (from/to/valor são os do original que ele desfaz).
 * "other" = lançamento que não cabe nos outros (ex.: mais de 2 linhas).
 */
export type TransactionType = "income" | "expense" | "transfer" | "refund" | "opening" | "reversal" | "other"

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
  /**
   * Conta do extrato de onde veio (só importados). O outro lado é a categoria, e é
   * só ele que dá pra trocar. Null = lançado à mão (não muda; corrige com estorno).
   */
  statement_account_id: string | null
  /**
   * Outra conta sua cujo extrato mostrou o mesmo dinheiro (ex.: pagamento de fatura,
   * na conta e no cartão). Os dois lados vêm de banco: não tem categoria pra trocar.
   */
  mirror_account_id: string | null
  /** Estorno: o id do lançamento que ele desfaz. */
  reverses_id: string | null
  /** Lançamento à mão que foi desfeito: continua no histórico, mas não conta mais. */
  reversed: boolean
  /**
   * Parcela de compra parcelada: de qual compra, qual parcela e de quantas (2 de 3).
   * Com data depois de hoje é prevista: ainda não caiu no cartão.
   */
  installment_plan_id: string | null
  installment_number: number | null
  installment_count: number | null
}

/** Parcela prevista (data depois de hoje), de GET .../installments/upcoming. */
export type UpcomingInstallment = {
  transaction_id: string
  occurred_on: string // AAAA-MM-DD
  description: string
  installment_number: number
  installment_count: number
  card_account_id: string
  /** Positivo: quanto a parcela vai pesar no cartão. */
  amount_cents: number
}

// ---------------------------------------------------------------------------
// Importação de extrato (api/internal/httpapi/imports.go)
// ---------------------------------------------------------------------------

export type ImportRow = {
  /** Identifica a linha em qualquer exportação futura; é a chave das escolhas. */
  key: string
  occurred_on: string // AAAA-MM-DD
  description: string
  /** Do ponto de vista da conta importada: negativo = saiu dela. */
  amount_cents: number
  /** Já está no Kova: vai ser pulada. */
  duplicate: boolean
  /** A conta usada da última vez com essa descrição. */
  suggested_account_id: string | null
  /** Lançamento de outro extrato que parece ser o mesmo dinheiro (ex.: pagamento de fatura). */
  mirror: ImportMirror | null
  /** Parcela lançada à mão que é esta linha "Parcela 2/3" da fatura. */
  installment: ImportInstallment | null
}

export type ImportInstallment = {
  transaction_id: string
  /** Da compra, como foi lançada à mão. */
  description: string
  purchased_on: string // AAAA-MM-DD
  installment_number: number
  installment_count: number
}

export type ImportMirror = {
  transaction_id: string
  occurred_on: string // AAAA-MM-DD
  description: string
  /** De qual extrato ele veio. */
  statement_account_id: string
  /** true: lá já é transferência pra esta conta. false: lá está "A classificar". */
  already_transfer: boolean
}

export type ImportPreview = {
  layout: "nubank_conta" | "nubank_cartao"
  account_id: string
  rows: ImportRow[]
  new: number
  duplicates: number
  /** Das novas, quantas parecem já estar no Kova por outro extrato. */
  mirrors: number
  /** Das novas, quantas são parcela de compra lançada à mão. */
  installments: number
}

export type ImportResult = {
  batch_id: string | null
  imported: number
  /** Casadas com um lançamento que já estava no Kova: de outro extrato ou parcela (não criaram nada novo). */
  linked: number
  skipped_existing: number
  skipped_by_you: number
}
