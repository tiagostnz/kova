import { EmptyHome } from "@/components/home/empty-home"
import { HeroCard } from "@/components/home/hero-card"
import { RecentList } from "@/components/home/recent-list"
import { SavingsList } from "@/components/home/savings-list"
import { getHomeData, type DevState } from "@/lib/data/home"

const devStates: DevState[] = ["carregando", "vazio", "erro", "negativo", "sem-pagamento"]

export default async function Home(props: PageProps<"/">) {
  const { estado } = await props.searchParams
  const devState = devStates.find((s) => s === estado)

  const data = await getHomeData(devState)
  const isEmpty = data.accounts.length === 0

  return (
    <div className="flex flex-col gap-10">
      {/* Saudação colada na logo (que fica no layout, logo acima). */}
      <p className="-mb-4 text-sm text-muted-foreground">Oi, {data.userName}!</p>

      {isEmpty ? (
        <EmptyHome userName={data.userName} />
      ) : (
        <>
          <HeroCard hero={data.hero} today={data.today} />
          <SavingsList savings={data.savings} />
          <RecentList transactions={data.recent} accounts={data.accounts} today={data.today} />
        </>
      )}
    </div>
  )
}
