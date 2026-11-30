/** Skeleton do Extrato: mesma forma da tela pronta (mês, totais, lista). */
export default function Loading() {
  const block = "animate-pulse rounded-md bg-skeleton motion-reduce:animate-none"

  return (
    <div className="mt-4 flex flex-col gap-6" aria-busy="true" aria-label="Carregando">
      <div className={`${block} h-7 w-28`} />
      <div className={`${block} h-9 w-full rounded-lg`} />
      <div className="grid grid-cols-2 gap-3">
        <div className={`${block} h-20 rounded-xl`} />
        <div className={`${block} h-20 rounded-xl`} />
      </div>
      {[0, 1].map((i) => (
        <div key={i} className="flex flex-col gap-2">
          <div className={`${block} h-3 w-16`} />
          <div className={`${block} h-36 w-full rounded-xl`} />
        </div>
      ))}
    </div>
  )
}
