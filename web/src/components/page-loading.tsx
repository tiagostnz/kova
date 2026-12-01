/** Carregando genérico: título e dois blocos. Sem animação pra quem pediu menos movimento. */
export function PageLoading() {
  const block = "animate-pulse rounded-md bg-skeleton motion-reduce:animate-none"
  return (
    <div className="mt-4 flex flex-col gap-4" aria-busy="true" aria-label="Carregando">
      <div className={`${block} h-7 w-40`} />
      <div className={`${block} h-4 w-64`} />
      <div className={`${block} h-24 w-full rounded-xl`} />
    </div>
  )
}
