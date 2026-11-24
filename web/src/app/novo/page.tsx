import { Plus } from "lucide-react"
import type { Metadata } from "next"

import { ComingSoon } from "@/components/coming-soon"

export const metadata: Metadata = { title: "Adicionar" }

export default function NovoPage() {
  return <ComingSoon icon={Plus} title="Adicionar" description="Registrar o que entrou, saiu ou foi pra uma caixinha." />
}
