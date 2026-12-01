# Front: onde mexer no visual

A base está pronta (estrutura, dados falsos, estados, acessibilidade). O visual é seu.
Este guia diz onde cada coisa mora.

## Rodando

```bash
cd web
npm run dev            # http://localhost:3000
```

## De onde vêm os dados

| `web/.env.local` | A tela mostra |
|---|---|
| `KOVA_MOCK=1` | Dados falsos (`src/lib/data/mock.ts`), sem login, banco nem API: bom pra mexer só no visual. |
| Sem ele (normal) | Pede login (`/entrar`) e mostra o **espaço aberto** (o pessoal ou uma Casa), buscado na API em Go (`KOVA_API_URL`, padrão `http://localhost:4000`). |

Pra ter dados de verdade: `docker compose up -d`, depois em `api/` rode
`go run ./cmd/migrate` e `go run ./cmd/api` (com `KOVA_API_SECRET`, veja o README).
Entre pelo "Entrar como dev" e, se quiser dados de exemplo, rode
`go run ./cmd/seed -dono dev:<seu nome>`: aparece uma "Casa de exemplo" no seletor.

Quem busca é `src/lib/data/*.ts`, usando `src/lib/api/client.ts`, e **só no servidor**
(`server-only`). O navegador nunca chama a API: sem CORS, a API continua presa em
`localhost`, e o token de quem está logado e os ids dos espaços não vazam. Se a API cai,
aparece a tela de erro. Ela nunca troca em silêncio pros dados falsos.

## Login e espaços

| Arquivo | O que é |
|---|---|
| `src/auth.ts` | Auth.js: Google e "Entrar como dev" (só em desenvolvimento, com `KOVA_DEV_LOGIN=1`). No primeiro login chama `POST /me`. |
| `src/lib/api/raw.ts` | Assina o token de 5 minutos pra API (`KOVA_API_SECRET`) e faz a chamada |
| `src/lib/session.ts` | Quem está logado e qual espaço está aberto (cookie `kova_espaco`; a API é quem confere se pode) |
| `components/app-shell/space-switcher.tsx` | O seletor "Meu / Casa" no topo |
| `app/entrar/page.tsx` | Tela de entrar |
| `app/casa/page.tsx` | O espaço aberto: dia do pagamento, quem é da Casa, convidar, criar Casa, sair |
| `app/convite/[token]/page.tsx` | O link de convite: "Fulano te chamou pra Casa X" e "Entrar na Casa" |

Configurar o Google: [login-google.md](login-google.md).

## Mudar o visual do app inteiro: `web/src/app/globals.css`

Tudo começa nos **tokens**, no topo do arquivo:

| Quero mudar... | Token |
|---|---|
| Uma cor da paleta | `--bloom-950` ... `--bloom-50` (paleta crua "Neural Bloom") |
| Fundo, texto, cards | `--background`, `--foreground`, `--card` |
| O selo "R$ 89 por dia" | `--chip`, `--chip-foreground`, `--chip-border` |
| A cor da logo | `--brand-fill` (violeta escuro no claro, lilás no escuro) |
| O brilho atrás da tela | `--backdrop` (nenhum no claro, brilho violeta no topo no escuro) |
| O botão de adicionar | `--cta` |
| As barras de progresso | `--progress`, `--progress-track` |
| A cor do "entrou" | `--money-in` |
| A espessura das bordas | `--outline` (hoje 1px) |
| O arredondamento | `--radius` |
| A velocidade das animações | `--dur-fast`, `--dur-base`, `--dur-slow` |

Cada token tem a versão clara (`:root`) e a escura (`@media (prefers-color-scheme: dark)`).
O escuro é a versão caprichada (noite violeta, brilho no topo, logo lilás); o claro é a
versão simples e fácil de ler (fundo lavanda claro, violeta, sem efeitos).
Mudou um, confira os dois temas.

Regra de ouro: **componente usa token de propósito** (`bg-highlight`, `text-muted-foreground`),
nunca a cor crua (`bg-[#AAA9FF]`). Assim, trocar a paleta é mexer num lugar só.

## Fontes: `web/src/app/layout.tsx`

- `Inter` pro texto (classe `font-sans`, padrão).
- `Unbounded` (larga, clima ACID) pra números grandes e títulos (classe `font-display`).

Pra trocar, é só importar outra do `next/font/google` e manter o nome da variável.

## Logo: `web/public/brand/kova.svg`

A palavra **KOVA** foi desenhada com a fonte **Backsteal** (ahweproject) e convertida em
contorno vetorial (SVG). O componente `components/brand/logo.tsx` usa o SVG como
**máscara** (utilitário `brand-mark` no `globals.css`): o formato vem do desenho e a cor
vem do token `--brand-fill`. Mudar a cor da logo é mexer só no token.

**Licença.** A Backsteal que temos é a versão demo, liberada **só pra uso pessoal**.
Por isso o arquivo da fonte **não** vai pro repositório (publicar o `.otf` no GitHub seria
redistribuir a fonte); só vai o desenho das quatro letras. Se o Kova virar algo comercial,
compre a licença comercial antes, no link do Readme da fonte.

Pra redesenhar (outra palavra ou outra fonte): carregue a fonte com
[opentype.js](https://github.com/opentypejs/opentype.js), gere o caminho com
`font.getPath(texto, 0, 0, 100)`, salve o `toPathData()` num `<path>` e atualize o
`aspect-ratio` do `brand-mark` com a largura e a altura do desenho.

## Ícones das contas: `web/src/lib/icons.ts`

Contas, categorias e caixinhas não usam emoji: o banco guarda uma **chave de ícone**
(`"food"`, `"plane"`, `"bank"`...) e este arquivo diz qual desenho cada chave usa.

- Ícone novo: adicione uma chave aqui (só letras minúsculas, números e hífen).
- Trocar o desenho de todos os ícones (outra biblioteca, outro traço): mexa só aqui e
  em `components/account-icon.tsx`. Nenhum dado muda.
- Chave desconhecida vira um círculo neutro, sem quebrar a tela.

## Peças da tela inicial: `web/src/components/`

| Arquivo | O que é |
|---|---|
| `home/hero-card.tsx` | O herói "quanto dá pra gastar" e os 3 estados dele; embaixo, o que já foi descontado e o comprometido em parcelas |
| `count-up.tsx` | O número contando ao abrir a tela |
| `progress-bar.tsx` | A barra com contorno que enche |
| `home/savings-list.tsx` | As caixinhas |
| `home/recent-list.tsx` | Últimos lançamentos |
| `home/empty-home.tsx` | Conta nova, sem nada |
| `app-shell/app-nav.tsx` | Barra de baixo (celular) / trilho lateral (desktop) |
| `app/loading.tsx` | Skeleton enquanto carrega |
| `app/error.tsx` | Tela de erro com "Tentar de novo" |

## Importar extrato: `/importar`

| Arquivo | O que é |
|---|---|
| `components/import/import-flow.tsx` | Os 3 passos: conta e arquivo, prévia com categoria por linha, resultado |
| `app/importar/actions.ts` | Server Actions que repassam o arquivo pra API (o navegador nunca chama a API) |
| `lib/import-options.ts` | Quais contas recebem extrato e as opções de categoria de cada linha (com teste) |

Não funciona com os dados falsos (`KOVA_MOCK=1`): importar grava de verdade. Pra testar
sem um extrato seu, use os arquivos inventados em `api/internal/importer/testdata/`.

Quando uma linha já está no Kova por **outro** extrato (o pagamento de fatura aparece na
conta e no cartão), a prévia mostra de onde ela é e já começa em "É o mesmo dinheiro":
confirmar casa as duas, sem duplicar. Pra testar, importe `nubank-conta.csv` no Nubank e
depois `nubank-cartao.csv` no cartão.

## Lançar à mão: `/lancar`

| Arquivo | O que é |
|---|---|
| `components/entry/entry-form.tsx` | A tela: abas Saiu / Entrou / Guardei / Transferi, valor, contas, descrição e data |
| `app/lancar/actions.ts` | Server Action que grava (confere tudo de novo antes de mandar pra API) |
| `lib/entry-form.ts` | O que cada aba grava e quais contas aparecem em cada ponta (com teste) |
| `lib/money.ts` (`parseBRL`) | Lê "30", "12,50", "1.234,56" em centavos, sem float (com teste) |
| `lib/installments.ts` | "3x de R$ 33,33": a mesma divisão da API, só pra mostrar antes de salvar (com teste) |

Gasto que sai do cartão ganha "Em quantas vezes". Em 2x ou mais vira compra parcelada: o
valor vira "Valor total" e a data vira "Data da compra" (a 1ª parcela cai nesse dia).

`/lancar?tipo=guardei` abre direto numa aba. Cada formulário manda uma chave única
(`idempotency_key`): clique duplo em "Salvar" não grava duas vezes. Depois de salvar, a
tela fica pronta pro próximo, na mesma aba e com as mesmas contas.

## Extrato: `/extrato`

| Arquivo | O que é |
|---|---|
| `app/extrato/page.tsx` | Mês, totais de entrou e saiu, lista por dia, aviso do que falta classificar |
| `components/extrato/recategorize-control.tsx` | Trocar a categoria de um importado direto na linha |
| `components/extrato/undo-control.tsx` | "Desfazer" de um lançamento feito à mão (pede confirmação na linha); numa parcela, "Desfazer compra" |
| `lib/extrato.ts` | Regras sem tela: navegar meses, somar, agrupar por dia, achar "A classificar", o que dá pra desfazer (com teste) |
| `lib/transaction-look.ts` | "Entrou / Saiu / Voltou / Saldo inicial": o mesmo jeito de mostrar na tela inicial e no Extrato |

URLs: `/extrato?mes=2026-10` abre outro mês; `/extrato?filtro=classificar` mostra só o que
falta classificar. Sem a API ligada, o Extrato mostra os dados falsos e não deixa reclassificar.

## Ver cada estado sem quebrar nada

Só em desenvolvimento, a URL força um estado da tela inicial:

| URL | Estado |
|---|---|
| `/?estado=carregando` | Segura 3s: mostra o skeleton |
| `/?estado=vazio` | Conta nova |
| `/?estado=erro` | A busca falhou |
| `/?estado=negativo` | O cartão passou do saldo |
| `/?estado=sem-pagamento` | Dia do pagamento não configurado |

Pra testar o tema escuro, mude o tema do sistema (ou no DevTools: Rendering →
`prefers-color-scheme: dark`). Pra testar "menos movimento": Rendering →
`prefers-reduced-motion: reduce`. As animações têm que sumir.

## Cuidados que já estão na base (não perca ao mexer)

- **Nada depende só de cor.** "Entrou/Saiu/Guardou" sempre tem ícone + palavra + sinal.
- **Menos movimento.** As durações vêm dos tokens `--dur-*`, que zeram com
  `prefers-reduced-motion`. Animação nova? Use esses tokens.
- **Leitor de tela.** O número animado tem uma cópia escondida com o valor final;
  barras têm `role="progressbar"` com rótulo.
- **iPhone.** A barra de baixo respeita a área segura (`env(safe-area-inset-bottom)`).
- **Dinheiro.** Sempre em centavos; formatar só com `Money` / `formatBRL` (Intl em pt-BR).
- **Classe de contorno.** Use `ink-border` (e `ink-border-t`, `ink-border-r`). Não crie
  utilitário que comece com `border-`: o `cn()` confunde com cor e descarta classe.

## Testes

```bash
cd web
npm test    # formatação em reais, datas no fuso de Brasília e a conta do herói
```
