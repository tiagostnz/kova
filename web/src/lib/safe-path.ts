/**
 * Pra onde voltar depois de entrar. Só caminho do próprio Kova ("/convite/..."), nunca
 * outro site: "//site.com" e "/\site.com" (alguns navegadores leem a barra invertida
 * como "//") viram "/".
 */
export function safePath(value: string | string[] | undefined): string {
  return typeof value === "string" && /^\/(?![/\\])/.test(value) ? value : "/"
}
