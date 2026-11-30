import { PenLine } from "lucide-react"
import type { Metadata } from "next"

import { ComingSoon } from "@/components/coming-soon"
import { EntryForm } from "@/components/entry/entry-form"
import { getAccountsPageData } from "@/lib/data/accounts"
import { parseKind } from "@/lib/entry-form"

export const metadata: Metadata = { title: "Lançar à mão" }

// /lancar?tipo=guardei abre direto na aba (ex.: atalho de uma caixinha).
export default async function LancarPage(props: PageProps<"/lancar">) {
  const { tipo } = await props.searchParams
  const data = await getAccountsPageData()

  if (!data.enabled) {
    return (
      <ComingSoon
        icon={PenLine}
        title="Lançar à mão"
        description="Lançar grava de verdade, então só funciona com a API ligada (KOVA_HOUSEHOLD_ID no web/.env.local)."
      />
    )
  }
  return <EntryForm accounts={data.accounts} today={data.today} initialKind={parseKind(tipo)} />
}
