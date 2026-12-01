# Entrar com Google: configurar

O login fica no Next (Auth.js). Pra ligar o "Entrar com Google", o Kova precisa de um
**app OAuth** no Google Cloud. É de graça e não precisa de cartão.

## 1. Projeto e tela de consentimento

1. Abra o [Google Cloud Console](https://console.cloud.google.com/) e crie um projeto
   (ex.: "Kova").
2. Vá em **Google Auth Platform** (no menu, ou buscando por "OAuth").
3. **Branding**: nome do app "Kova" e o seu e-mail de suporte.
4. **Audience**: tipo **External**, e deixe em **Testing**. Em **Test users**, adicione o
   seu Gmail e o de quem vai dividir a Casa com você. Em modo de teste, só esses e-mails
   conseguem entrar (até 100), e isso basta enquanto o Kova é pra uso de vocês.

O Kova só pede o básico (`openid`, `email`, `profile`): nome, e-mail e um id. Nada de
Drive, contatos ou Gmail.

## 2. Credencial

1. Em **Clients**, crie um **OAuth client ID** do tipo **Web application**.
2. **Authorized JavaScript origins**: `http://localhost:3000`
3. **Authorized redirect URIs**: `http://localhost:3000/api/auth/callback/google`
4. Copie o **Client ID** e o **Client secret**.

Quando o Kova for publicado, adicione também o endereço público nos dois campos
(ex.: `https://kova.exemplo.com` e `https://kova.exemplo.com/api/auth/callback/google`).

## 3. No Kova

No `web/.env.local` (que não vai pro git):

```
AUTH_GOOGLE_ID=<Client ID>
AUTH_GOOGLE_SECRET=<Client secret>
```

Reinicie o `npm run dev`. O botão "Entrar com Google" aparece na tela de entrar.

O **Client secret** é senha: nunca vai pro GitHub, pra print nem pro chat. Se vazar,
gere outro no mesmo lugar e apague o antigo.

## Como fica a identidade

- A pessoa é reconhecida pelo id que o Google dá (`google:<id>`), não pelo e-mail.
  Trocar de e-mail no Google não cria outra pessoa no Kova.
- O "Entrar como dev" (sem senha, só com um nome) existe só em desenvolvimento e só com
  `KOVA_DEV_LOGIN=1`. Ele usa `dev:<nome>`, então "Tiago" pelo dev e "Tiago" pelo Google
  são duas pessoas diferentes.
