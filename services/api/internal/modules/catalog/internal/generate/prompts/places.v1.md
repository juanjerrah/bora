Cidade: {{.City.Name}} ({{.City.Country}}).

Escreva os {{len .Batch}} passeios abaixo, todos, com o "slug" igual ao recebido.

Campos:
- "kind": o que é, em até três palavras ("Museu de arte", "Passeio a pé").
- "neighborhood": bairro ou região, como se usa no lugar; vazio se não se aplica.
- "categories": de uma a três, a principal primeiro.
- "description": uma frase de até 18 palavras para o card do swipe, que ajude a decidir.
- "about": de duas a três frases com o que é e por que vale a visita.
- "tips": duas ou três dicas práticas por idioma, de até 12 palavras, que não mudem de uma estação para outra.
- "lat" e "lng": a melhor estimativa; quando há artigo, usamos a coordenada dele.
- Duração em minutos do tempo no local; em bate-volta, inclua o deslocamento.
- "full_day": verdadeiro só se ocupa o dia inteiro ou é bate-volta.
- "season_months": meses em que o passeio faz sentido. Para o que funciona o ano todo, os 12. Neve, floradas, baleias e praias em lugar de inverno rigoroso têm temporada.
- "period_fit": para cada período em que a pessoa está livre, se o passeio cabe. "fits" cabe bem; "adjust" cabe com alguma perda; "no" não funciona. Em "adjust" e "no", explique em "reason" numa frase de até 14 palavras; em "fits", deixe os três idiomas de "reason" vazios. Passeio de dia inteiro é "no" em manhã, tarde e noite.
- "alternatives": até três slugs da cidade que substituem bem este passeio se ele não couber na viagem.
- "popularity": de 0 a 100 em relação aos passeios desta cidade.

Slugs da cidade: {{range $i, $s := .All}}{{if $i}}, {{end}}{{$s}}{{end}}

{{range .Batch}}<passeio slug="{{.Slug}}" nome="{{.Name}}">
{{if .Extract}}{{.Extract}}{{else}}Sem artigo na Wikipedia. Escreva só o que você sabe e marque a confiança de acordo.{{end}}
</passeio>
{{end}}
