# Front: onde mexer no visual

A base está pronta (estrutura, dados falsos, estados, acessibilidade). O visual é seu.
Este guia diz onde cada coisa mora.

## Rodando

```bash
docker compose up -d   # não é obrigatório ainda: a tela usa dados falsos
cd web
npm run dev            # http://localhost:3000
```

## Mudar o visual do app inteiro: `web/src/app/globals.css`

Tudo começa nos **tokens**, no topo do arquivo:

| Quero mudar... | Token |
|---|---|
| Uma cor da paleta | `--night`, `--amber`, `--blue`... (paleta crua) |
| Fundo, texto, cards | `--background`, `--foreground`, `--card` |
| O selo "R$ 89 por dia" | `--chip`, `--chip-foreground`, `--chip-border` |
| A cor da logo | `--brand-fill` (sólida no claro, degradê no escuro) |
| O botão de adicionar | `--cta` |
| As barras de progresso | `--progress`, `--progress-track` |
| A cor do "entrou" | `--money-in` |
| A espessura das bordas | `--outline` (hoje 1px) |
| O arredondamento | `--radius` |
| A velocidade das animações | `--dur-fast`, `--dur-base`, `--dur-slow` |

Cada token tem a versão clara (`:root`) e a escura (`@media (prefers-color-scheme: dark)`).
O escuro é a versão caprichada (paleta do pôster, âmbar, logo em degradê); o claro é a
versão simples e fácil de ler (fundo claro, azul, sem efeitos).
Mudou um, confira os dois temas.

Regra de ouro: **componente usa token de propósito** (`bg-highlight`, `text-muted-foreground`),
nunca a cor crua (`bg-[#AAA9FF]`). Assim, trocar a paleta é mexer num lugar só.

## Fontes: `web/src/app/layout.tsx`

- `Inter` pro texto (classe `font-sans`, padrão).
- `Unbounded` (larga, clima ACID) pra logo, números grandes e títulos (classe `font-display`).

Pra trocar, é só importar outra do `next/font/google` e manter o nome da variável.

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
| `home/hero-card.tsx` | O herói "quanto dá pra gastar" e os 3 estados dele |
| `count-up.tsx` | O número contando ao abrir a tela |
| `progress-bar.tsx` | A barra com contorno que enche |
| `home/savings-list.tsx` | As caixinhas |
| `home/recent-list.tsx` | Últimos lançamentos |
| `home/empty-home.tsx` | Conta nova, sem nada |
| `app-shell/app-nav.tsx` | Barra de baixo (celular) / trilho lateral (desktop) |
| `app/loading.tsx` | Skeleton enquanto carrega |
| `app/error.tsx` | Tela de erro com "Tentar de novo" |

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
