import { ReceiptText } from "lucide-react"
import type { Metadata } from "next"

import { ComingSoon } from "@/components/coming-soon"

export const metadata: Metadata = { title: "Extrato" }

export default function ExtratoPage() {
  return <ComingSoon icon={ReceiptText} title="Extrato" description="Tudo que entrou, saiu e foi guardado, mês a mês." />
}
