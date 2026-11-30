import { FileUp } from "lucide-react"
import type { Metadata } from "next"

import { ComingSoon } from "@/components/coming-soon"
import { ImportFlow } from "@/components/import/import-flow"
import { getImportPageData } from "@/lib/data/import"

export const metadata: Metadata = { title: "Importar extrato" }

export default async function ImportarPage() {
  const data = await getImportPageData()

  if (!data.enabled) {
    return (
      <ComingSoon
        icon={FileUp}
        title="Importar extrato"
        description="A importação grava de verdade, então só funciona com a API ligada (KOVA_HOUSEHOLD_ID no web/.env.local)."
      />
    )
  }
  return <ImportFlow accounts={data.accounts} today={data.today} />
}
