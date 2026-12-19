# Dívida técnica

Ajustes conhecidos que ficaram para depois.

## DT-01 · Listar passeios só depois que as imagens carregarem

**Onde:** app, fluxo de catálogo e descoberta. Buscar um país ou estado → escolher um dos resultados → abrir a cidade.

**O que acontece:** os textos aparecem antes das fotos. Por alguns milissegundos, cada miniatura mostra a ilustração padrão e só depois a foto.

**O que se espera:** a lista aparecer já com as imagens carregadas.

**Causa:** [DestinationScreen](../apps/mobile/src/modules/explore/DestinationScreen.tsx) mostra a lista assim que a API responde. O [PlacePhoto](../apps/mobile/src/shared/PlacePhoto.tsx) desenha a ilustração por baixo e a foto entra quando o download termina, com uma transição de 200 ms.

**Caminho sugerido:** manter o esqueleto de carregamento até as miniaturas da primeira página estarem em cache (por exemplo, com `Image.prefetch` do `expo-image`, enviando o mesmo `User-Agent` que o `PlacePhoto` usa, porque a Wikimedia recusa o padrão do Android).

**Cuidados:**

- Ter um tempo limite: em rede lenta ou com uma imagem quebrada, a lista tem de aparecer mesmo assim, com a ilustração.
- Passeio sem foto não entra na espera.
- Vale para a primeira página. As seguintes (rolagem) podem ser pré-carregadas antes de entrar na lista.
- O mesmo efeito pode acontecer nos cards de "Populares" e em "Perto de você". Decidir se entram no mesmo ajuste.
