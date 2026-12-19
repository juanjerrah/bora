# Bora · marca para implementar

Pacote com tudo do guia da marca e das aplicações do Bora, preparado para uma IDE (ou pessoa desenvolvedora) aplicar no monorepo.
Fonte da verdade visual: o quadro "Bora · Logo e identidade visual" (https://claude.ai/artifact/MLaG6kWDpxVGxA214cWqUX). Os arquivos aqui foram gerados dele.

## Prompt sugerido para a IDE

> Leia `LEIAME.md` desta pasta inteira antes de começar. Implemente a marca do Bora no monorepo seguindo a seção "Ordem de implementação", um passo por commit: (1) tokens no `packages/ui`, (2) fonte, (3) componentes `BoraLogo`/`BoraSymbol`, (4) ícone do app e splash nativo no `apps/mobile`, (5) splash animado `BoraSplash` no layout raiz do Expo Router. Use os arquivos de `codigo/` e `tokens/` como base, sem redesenhar o logo. Respeite as regras de dependência entre módulos (eslint-plugin-boundaries): a marca fica em `packages/ui`. Confira cada passo contra os PNGs de `guia/` e `aplicacoes/` e rode lint, typecheck e o app no simulador no fim.

## Estrutura

```
LEIAME.md                 este arquivo
guia/                     5 pranchas do guia (PNG 2x + HTML com o código de cada uma)
  01-logo  02-cores  03-tipografia  04-icone-e-elementos  05-usos-incorretos
aplicacoes/               peças de marca (PNG + HTML)
  splash.*                          splash estático 390×844 (PNG 3x)
  splash-animado.html               referência da animação (abra no navegador; clique para repetir)
  post-1080.*                       post de rede social 1080×1080
  compartilhar-roteiro-1080x1920.*  imagem gerada ao compartilhar um roteiro (P-10)
  loja-3-telas.*                    3 imagens para App Store / Google Play
  assinatura-email-design.*         design da assinatura
  assinatura-email.html             assinatura pronta para cliente de e-mail (tabela, estilos inline)
assets/
  logo/       bora-logo-{cor,negativo,uma-cor,branco}.{svg,png}
  simbolo/    bora-simbolo-{cor,negativo,uma-cor,branco}.{svg,png}
  icone-app/  ios-1024, play-store-512, android-adaptativo-frente-1024 (e 432), apple-touch-icon-180, favicon (svg, 16, 32, 48)
  splash/     splash-logo-negativo-1200.png, splash-logo-branco-1200.png, splash-transparente-1024.png
  email/      email-icone-144.png (cantos já arredondados)
tokens/
  bora-brand.json   cores, tipografia, regras do logo, frase e linha do tempo da animação
  bora-brand.ts     mesmos valores para o packages/ui (TypeScript)
  bora-brand.css    variáveis CSS para web/admin
codigo/
  logo-geometry.ts  desenho do logo em caminhos SVG (gerado, não editar à mão)
  BoraLogo.tsx      <BoraLogo/> e <BoraSymbol/> com react-native-svg
  BoraSplash.tsx    splash animado com Reanimated + react-native-svg
fonts/              Plus Jakarta Sans 400–800 (woff2, para web/admin e para os HTML deste pacote)
```

Os HTML de `guia/` e `aplicacoes/` abrem direto no navegador (usam `../fonts`). Servem para ler medidas, cores e espaçamentos exatos.

## Ordem de implementação

### 1. Tokens (`packages/ui`)

O `packages/ui` já tem o petróleo `#0F766E` e a Plus Jakarta Sans. Mesclar `tokens/bora-brand.ts` sem quebrar os nomes atuais:

| Token | Hex | Nome | No packages/ui | Uso |
|---|---|---|---|---|
| `brand` | `#0F766E` | Petróleo | já existe | Logo, ação principal, fundos de marca. Texto branco sobre ele: 5,4:1 |
| `brand-deep` | `#0F5F58` | Petróleo escuro | já existe | Texto sobre fundos claros de marca, estado pressionado |
| `brand-mint` | `#8CC9BD` | Menta | **novo** | Card de trás do logo, ilustrações. Nunca texto |
| `brand-soft` | `#E3F3F0` | Menta clara | já existe | Fundos suaves, selos, chips |
| `sun` | `#FF7A50` | Sol | **novo** | Destaque só em formas (pontos, carimbos). Texto sobre ele em `ink` (6,5:1). Nunca texto sobre branco (2,6:1) |
| `sun-text` | `#B4451F` | Sol texto | **novo** | Laranja quando precisa ser texto (5,5:1 sobre branco) |
| `ink` | `#15201F` | Tinta | já existe | Texto principal, logo em uma cor |
| `surface-muted` | `#F4F7F6` | Névoa | já existe | Fundo neutro de painéis |

Regra: no app, o **petróleo continua sendo a cor de ação** (botões, aba ativa, links). O Sol é cor de marca, usado com pouca área (cerca de 5% de uma peça).

### 2. Fonte

`npx expo install @expo-google-fonts/plus-jakarta-sans expo-font` e carregar 400, 500, 600, 700 e 800 com `useFonts` no layout raiz. Os nomes estão em `brandFont` (`tokens/bora-brand.ts`).

| Estilo | Tamanho/entrelinha | Peso | Espaçamento |
|---|---|---|---|
| display | 56/60 | 800 | −2% |
| title | 28/34 | 800 | −2% |
| subtitle | 18/24 | 700 | 0 |
| body | 15/22 | 400 | 0 |
| caption | 13/18 | 600 | 0 |

### 3. Logo (`BoraLogo`, `BoraSymbol`)

- `npx expo install react-native-svg`.
- Copiar `codigo/logo-geometry.ts` e `codigo/BoraLogo.tsx` para `packages/ui/src/brand/` e exportar no índice do pacote.
- `<BoraLogo height={32} variant="color" />`. Variantes: `color` (sobre branco/névoa), `reverse` (sobre petróleo ou foto com véu petróleo 60%), `mono` (tinta).
- `<BoraSymbol height={40} />`: só o card, para avatares, cabeçalhos estreitos e marca d'água.

Regras do logo (prancha 01 e 05):
- O card faz o papel do "b": **card e "ora" nunca se separam**, e o card nunca fica reto no logo completo.
- Área de proteção: a altura do "x" (altura do "o") livre em volta.
- Tamanho mínimo: logo com 24 px de altura (8 mm no papel); símbolo com 20 px. Abaixo disso, use o favicon (card reto, sem o card de trás).
- Não distorcer, não recolorir, não pintar o "ora" de Sol, não aplicar sobre fundo sem contraste (ex.: logo colorido sobre Menta).
- Sempre usar os componentes ou os arquivos de `assets/`, nunca redesenhar o logo com texto + fonte.

### 4. Ícone do app e splash nativo (`apps/mobile`)

Copiar `assets/icone-app/` e `assets/splash/` para `apps/mobile/assets/` e ajustar o `app.json`/`app.config.ts` (conferir os nomes das chaves na documentação da versão do Expo em uso):

```json
{
  "expo": {
    "icon": "./assets/icone-app/ios-1024.png",
    "android": {
      "adaptiveIcon": {
        "foregroundImage": "./assets/icone-app/android-adaptativo-frente-1024.png",
        "backgroundColor": "#0F766E"
      }
    },
    "web": { "favicon": "./assets/icone-app/favicon-48.png" },
    "plugins": [
      ["expo-splash-screen", {
        "backgroundColor": "#0F766E",
        "image": "./assets/splash/splash-transparente-1024.png",
        "imageWidth": 200
      }]
    ]
  }
}
```

O splash nativo fica **só petróleo, sem logo** (imagem transparente), para emendar sem salto no splash animado. Se a equipe preferir um splash nativo com logo, use `splash-logo-negativo-1200.png`; nesse caso, pule a animação ou comece dela já no estado final.

O `ios-1024.png` é quadrado e sem cantos arredondados (o sistema arredonda). A camada de frente do Android já respeita a zona segura do ícone adaptável.

### 5. Splash animado (`BoraSplash`)

- `npx expo install react-native-reanimated react-native-worklets` (se ainda não estiverem) e conferir o plugin do Babel exigido pela versão.
- Copiar `codigo/BoraSplash.tsx` para `packages/ui/src/brand/`.
- No layout raiz do Expo Router (`apps/mobile/src/app/_layout.tsx`), algo como:

```tsx
import * as SplashScreen from 'expo-splash-screen';
import { useState } from 'react';
import { StyleSheet } from 'react-native';
import Animated, { FadeOut } from 'react-native-reanimated';
import { BoraSplash } from '@bora/ui'; // ajuste ao nome real do pacote

SplashScreen.preventAutoHideAsync();

export default function RootLayout() {
  const [fontsLoaded] = useFonts({ /* Plus Jakarta Sans 400–800 */ });
  const [splashDone, setSplashDone] = useState(false);
  if (!fontsLoaded) return null; // o splash nativo continua na tela

  return (
    <>
      <Stack />
      {!splashDone && (
        <Animated.View
          style={StyleSheet.absoluteFill}
          exiting={FadeOut.duration(250)}
          onLayout={() => SplashScreen.hideAsync()}
        >
          <BoraSplash
            onFinish={() => setSplashDone(true)}
            taglineFontFamily="PlusJakartaSans_600SemiBold"
          />
        </Animated.View>
      )}
    </>
  );
}
```

Linha do tempo (igual à referência `aplicacoes/splash-animado.html`; "u" = unidades do logo em `logo-geometry.ts`):

| Início | Duração | Curva (cubic-bezier) | O que acontece |
|---|---|---|---|
| 0,20 s | 950 ms | 0.3, 0.6, 0.25, 1 | Cards (frente + trás + b) entram da direita: de x = fora da tela, y = −700 u, 26° → aos 68% x = −260 u, −6° → 0 |
| 0,65 s | 700 ms | 0.2, 0.8, 0.2, 1 | Card de trás encaixa: x +600 u → 0, opacidade 0 → 1 |
| 0,90 s | 420 ms | 0.3, 1.6, 0.5, 1 | "b" aparece: escala 0,3 → 1, opacidade 0 → 1 |
| 1,25 / 1,38 / 1,51 s | 560 ms | 0.2, 0.9, 0.25, 1.15 | "o", "r", "a" saem de trás do card: x −520 u → 0, escala 0,55 → 1; opacidade cheia aos 35% |
| 2,05 s | 600 ms | ease-out | Frase sobe 12 px e aparece |

Com "reduzir movimento" ativo no sistema, o componente mostra o estado final e chama `onFinish` em 0,4 s. As letras ficam por baixo dos cards na ordem de desenho, por isso parecem sair de trás deles.

Os dois componentes passaram no typecheck com React Native 0.89, Reanimated 4.8 e react-native-svg 15.16, mas **não foram rodados em aparelho**. Conferir no simulador contra a referência HTML.

### 6. Peças que não são código de app

- **Compartilhar roteiro (P-10):** `aplicacoes/compartilhar-roteiro-1080x1920` é o layout da imagem que o app gera. Cabeçalho petróleo com logo negativo, nome da cidade em 150 px/800, "N dias em mês · N passeios", depois os dias (pílula numerada: Dia 1 petróleo, Dia 2 índigo `#4C5BB5`, como no design system), "+ N dias no roteiro" e rodapé "Feito no Bora". Lisboa e os passeios são conteúdo de exemplo.
- **Loja de apps:** `aplicacoes/loja-3-telas.png` é o conceito das 3 imagens (títulos: "Arraste pra escolher o que fazer", "Seu roteiro, organizado por dia", "Tudo no mapa, na ordem certa"). Para publicar, trocar os aparelhos desenhados por capturas reais do app nos tamanhos exigidos por cada loja.
- **Post 1080×1080:** modelo para redes sociais.
- **Assinatura de e-mail:** `aplicacoes/assinatura-email.html` já está em tabela com estilos inline. Hospedar `assets/email/email-icone-144.png` numa URL pública, trocar `[URL_PUBLICA]` e os campos entre colchetes.

## Critérios de aceite

- Nenhuma tela usa o logo fora de `BoraLogo`/`BoraSymbol` ou dos arquivos de `assets/`.
- O laranja `sun` não aparece como cor de texto sobre fundo claro; texto laranja usa `sun-text`.
- Botões e ações seguem no petróleo `brand`.
- Ícone do app e splash nativo em petróleo; a passagem do splash nativo para o animado não pisca nem salta.
- Com "reduzir movimento" ligado, o app abre sem a animação.
- Tipografia em Plus Jakarta Sans nos estilos da tabela.
