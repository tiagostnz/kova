/**
 * Skeleton da tela inicial: mesma forma da tela pronta, pra nada "pular"
 * quando os dados chegam. Veja com /?estado=carregando.
 */
export default function Loading() {
  const block = "animate-pulse rounded-md bg-skeleton motion-reduce:animate-none"

  return (
    <div className="flex flex-col gap-10" aria-busy="true" aria-label="Carregando">
      <div className={`${block} h-4 w-20`} />

      <div className="flex flex-col">
        <div className={`${block} h-4 w-44`} />
        <div className={`${block} mt-2 h-11 w-60`} />
        <div className={`${block} mt-3 h-6 w-40`} />
        <div className={`${block} mt-6 h-2.5 w-full rounded-full`} />
      </div>

      <div className="flex flex-col gap-3">
        <div className={`${block} h-5 w-28`} />
        {[0, 1, 2].map((i) => (
          <div key={i} className={`${block} h-20 w-full rounded-xl`} />
        ))}
      </div>
    </div>
  )
}
