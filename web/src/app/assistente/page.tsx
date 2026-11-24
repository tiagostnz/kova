import { MessageCircle } from "lucide-react"
import type { Metadata } from "next"

import { ComingSoon } from "@/components/coming-soon"

export const metadata: Metadata = { title: "Assistente" }

export default function AssistentePage() {
  return <ComingSoon icon={MessageCircle} title="Assistente" description="Pergunte sobre seus gastos em português." />
}
