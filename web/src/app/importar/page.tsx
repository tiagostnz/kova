import { FileUp } from "lucide-react"
import type { Metadata } from "next"

import { ComingSoon } from "@/components/coming-soon"
import { ImportFlow } from "@/components/import/import-flow"
import { getAccountsPageData } from "@/lib/data/accounts"

export const metadata: Metadata = { title: "Importar extrato" }

export default async function ImportarPage() {
  const data = await getAccountsPageData()

  if (!data.enabled) {
    return (
      <ComingSoon
        icon={FileUp}
        title="Importar extrato"
        description={
          data.reason === "viewer"
            ? "Nesta Casa você só visualiza. Peça pra quem administra te deixar lançar."
            : "A importação grava de verdade, então não funciona com os dados de exemplo (KOVA_MOCK=1)."
        }
      />
    )
  }
  return <ImportFlow accounts={data.accounts} today={data.today} />
}
