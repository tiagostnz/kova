// Ícones das contas, categorias e caixinhas como TOKENS.
//
// O banco guarda só a chave ("food", "plane"...), nunca um emoji nem um SVG.
// Assim o visual dos ícones muda aqui, num lugar só, e todo o app acompanha:
// dá pra trocar a biblioteca, o traço ou o tamanho sem mexer em dado nenhum.
//
// A API só aceita chaves no formato [a-z0-9-]; quem decide quais existem é este arquivo.
// Chave desconhecida (ex.: criada por uma versão mais nova do app) cai no `fallback`.

import {
  Banknote,
  Briefcase,
  Bus,
  Car,
  Circle,
  Coffee,
  CreditCard,
  Dumbbell,
  Gamepad2,
  Gift,
  GraduationCap,
  Headphones,
  Inbox,
  HeartPulse,
  House,
  Landmark,
  Laptop,
  PiggyBank,
  Plane,
  ShieldCheck,
  Shirt,
  ShoppingCart,
  Smartphone,
  Ticket,
  Tv,
  Utensils,
  Wallet,
  type LucideIcon,
} from "lucide-react"

export const accountIcons = {
  // Onde o dinheiro fica
  bank: { icon: Landmark, label: "Banco" },
  wallet: { icon: Wallet, label: "Carteira" },
  cash: { icon: Banknote, label: "Dinheiro" },
  card: { icon: CreditCard, label: "Cartão" },
  // Caixinhas
  piggy: { icon: PiggyBank, label: "Cofrinho" },
  plane: { icon: Plane, label: "Viagem" },
  shield: { icon: ShieldCheck, label: "Reserva" },
  ticket: { icon: Ticket, label: "Ingresso" },
  gift: { icon: Gift, label: "Presente" },
  study: { icon: GraduationCap, label: "Estudo" },
  // Entradas
  briefcase: { icon: Briefcase, label: "Salário" },
  laptop: { icon: Laptop, label: "Freela" },
  // Gastos
  food: { icon: Utensils, label: "Comida" },
  coffee: { icon: Coffee, label: "Café" },
  cart: { icon: ShoppingCart, label: "Mercado" },
  bus: { icon: Bus, label: "Transporte" },
  car: { icon: Car, label: "Carro" },
  tv: { icon: Tv, label: "Assinaturas" },
  music: { icon: Headphones, label: "Música" },
  game: { icon: Gamepad2, label: "Jogos" },
  home: { icon: House, label: "Casa" },
  health: { icon: HeartPulse, label: "Saúde" },
  gym: { icon: Dumbbell, label: "Academia" },
  clothes: { icon: Shirt, label: "Roupas" },
  phone: { icon: Smartphone, label: "Celular" },
  // Criada pelo sistema na importação ("A classificar")
  inbox: { icon: Inbox, label: "A classificar" },
} satisfies Record<string, { icon: LucideIcon; label: string }>

export type AccountIconKey = keyof typeof accountIcons

const fallback: LucideIcon = Circle

export function iconFor(key: string | null | undefined): LucideIcon {
  if (key && key in accountIcons) return accountIcons[key as AccountIconKey].icon
  return fallback
}
