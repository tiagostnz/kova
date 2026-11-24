import { PiggyBank } from "lucide-react"
import type { Metadata } from "next"

import { ComingSoon } from "@/components/coming-soon"

export const metadata: Metadata = { title: "Caixinhas" }

export default function CaixinhasPage() {
  return <ComingSoon icon={PiggyBank} title="Caixinhas" description="Suas metas, com nome, ícone e quanto falta." />
}
