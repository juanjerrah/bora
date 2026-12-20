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

## DT-02 · Guardar no aparelho as escolhas ainda não enviadas

**Onde:** app, baralho e detalhes do passeio ([swipeQueue](../apps/mobile/src/modules/discover/swipeQueue.ts)).

**O que acontece:** sem internet, as escolhas esperam numa fila em memória e são enviadas quando ela volta. Se o app for fechado antes disso, elas se perdem.

**O que se espera:** a fila sobreviver ao fechamento do app.

**Caminho sugerido:** gravar a fila no aparelho a cada mudança e retomá-la ao abrir, depois de restaurar a sessão. Cada item já leva a conta que o criou; guardar só o id e se ela era anônima.

## DT-03 · Abrir o roteiro sem internet

**Onde:** app, roteiro e mapa ([queries](../apps/mobile/src/modules/itinerary/queries.ts)).

**O que acontece:** o roteiro só fica em memória. Abrir o app sem internet mostra o erro de conexão.

**O que se espera:** o último roteiro carregado aparecer, só para leitura (RNF-09).

**Caminho sugerido:** persistir no aparelho as leituras da área `itinerary` do TanStack Query, por conta, e apagá-las ao sair.

## DT-04 · Tirar as fotos das avaliações do PostgreSQL

**Onde:** API, módulo `media` ([store](../services/api/internal/modules/media/internal/infra/store.go)).

**O que acontece:** as fotos ficam numa coluna do banco, e o envio passa pela API, que reduz a imagem na hora.

**O que se espera:** envio direto para um armazenamento de arquivos com URL assinada e miniatura feita pela fila (RNF-06), com CDN na entrega.

**Por que ficou assim:** a nuvem ainda não foi escolhida (P-27).

**Caminho sugerido:** trocar só o `Store` do módulo, copiar as fotos e devolver endereços completos. O app já aceita os dois formatos.

**Cuidados:** até lá o banco e o backup crescem com as fotos, até uns 500 KB por foto. Não abrir para muita gente antes disto.

## DT-05 · Avisos no celular

**Onde:** app e módulo `notifications`.

**O que falta:** o aviso para avaliar depois da viagem (RF-50) e o item "Avisos do roteiro" nas preferências (RF-63).

**Por que ficou de fora:** o roteiro guarda o mês, não as datas (P-05), então não há como saber quando a viagem acabou. O push também precisa de uma conta no Firebase.

**Enquanto isso:** no mês da viagem e no seguinte, cada passeio do roteiro mostra "Já foi? Avaliar".

## DT-06 · Moderação e dados da conta antes de publicar nas lojas

**O que falta:**

- Filtro automático de imagem. Hoje só o texto passa por filtro; foto imprópria depende de denúncia.
- Bloquear uma pessoa. A Apple costuma pedir isso em apps com conteúdo de usuários.
- Revogar o token do "Sign in with Apple" ao excluir a conta. A Apple exige; hoje a conta é apagada, mas o vínculo continua nos ajustes do iPhone.
- Exportar os dados da conta (RNF-04).
