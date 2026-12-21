// Package domain tem as regras do catálogo que não dependem de banco, rede nem HTTP.
package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// Idiomas do conteúdo (P-14). Sem tradução, o texto cai para inglês (P-25).
const (
	PT = "pt-BR"
	EN = "en-US"
	ES = "es-ES"
)

// Langs são os idiomas do catálogo.
var Langs = []string{PT, EN, ES}

// Text é um texto por idioma.
type Text map[string]string

// In devolve o texto no idioma pedido, ou em inglês, ou no que houver.
func (t Text) In(lang string) string {
	for _, l := range []string{lang, EN, PT, ES} {
		if t[l] != "" {
			return t[l]
		}
	}
	return ""
}

// TextList é uma lista de textos por idioma.
type TextList map[string][]string

// In segue a mesma regra de Text.In.
func (t TextList) In(lang string) []string {
	for _, l := range []string{lang, EN, PT, ES} {
		if len(t[l]) > 0 {
			return t[l]
		}
	}
	return []string{}
}

// Valores aceitos. Categories são os interesses do perfil, para o baralho ordenar por eles (P-08).
var (
	Categories = []string{
		"beaches", "nature", "museums", "food", "viewpoints",
		"history", "street_art", "nightlife", "adventure", "shopping",
	}
	BestTimes   = []string{"early_morning", "morning", "midday", "afternoon", "sunset", "night", "any"}
	Periods     = []string{"full_day", "morning", "afternoon", "night"}
	FitStatuses = []string{"fits", "adjust", "no"}
	Confidences = []string{"high", "medium", "low"}
	Rains       = []string{"low", "medium", "high"}
)

// Situação de um passeio ou cidade na revisão.
const (
	StatusDraft    = "draft"
	StatusApproved = "approved"
	StatusRejected = "rejected"
)

// Source diz de onde veio um campo e quanto confiar nele (P-23).
type Source struct {
	Source     string `json:"source"`
	Confidence string `json:"confidence"`
}

// Sources é a fonte de cada campo.
type Sources map[string]Source

const (
	// SourceCuration marca o que uma pessoa escreveu no painel.
	SourceCuration = "curadoria"
	// SourceGoogle marca o que veio do Google Maps.
	SourceGoogle = "google"
)

// Point é uma coordenada.
type Point struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// Valid confere os limites; (0, 0) é quase sempre um campo vazio.
func (p Point) Valid() bool {
	return math.Abs(p.Lat) <= 90 && math.Abs(p.Lng) <= 180 && (p.Lat != 0 || p.Lng != 0)
}

// DistanceM é a distância em linha reta, em metros (P-03).
func (p Point) DistanceM(q Point) float64 {
	rad := math.Pi / 180
	dLat, dLng := (q.Lat-p.Lat)*rad, (q.Lng-p.Lng)*rad
	h := math.Pow(math.Sin(dLat/2), 2) + math.Cos(p.Lat*rad)*math.Cos(q.Lat*rad)*math.Pow(math.Sin(dLng/2), 2)
	return 2 * 6_371_000 * math.Asin(math.Sqrt(h))
}

// MonthClimate é o clima típico do destino num mês.
type MonthClimate struct {
	Month    int    `json:"month"`
	TempMinC int    `json:"temp_min_c"`
	TempMaxC int    `json:"temp_max_c"`
	Rain     string `json:"rain"`
	Text     Text   `json:"text"`
}

// Fit diz se o passeio cabe num período do dia. Reason vem quando não cabe bem (RF-43).
type Fit struct {
	Status string `json:"status"`
	Reason Text   `json:"reason"`
}

// Destination é um país, estado ou cidade.
type Destination struct {
	ID, Slug, Kind, ParentID string
	CountryCode, Code        string
	Name, Locative, Tagline  Text
	CountryName, RegionName  Text
	RegionCode               string
	Geo                      *Point
	Climate                  []MonthClimate
	Popularity               int
	CountryRank, WorldRank   *int
	Status                   string
	WikipediaTitle           string
	PlacesCount              int
	// Cover é a foto de um passeio da cidade; vazio se nenhum passeio publicado tem foto.
	Cover     *Photo
	UpdatedAt time.Time
}

// Photo é uma foto de licença livre (P-24).
type Photo struct {
	ID             string
	URL, ThumbURL  string
	PageURL        string
	Width, Height  int
	Source         string
	Author         string
	License        string
	LicenseURL     string
	CreditRequired bool
}

// GooglePlace é o que o Google Maps diz de um lugar.
type GooglePlace struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Geo         Point           `json:"geo"`
	Closed      bool            `json:"closed"` // fechou de vez
	Rating      *float64        `json:"rating"`
	RatingCount int             `json:"rating_count"`
	MapsURL     string          `json:"maps_url"`
	Hours       json.RawMessage `json:"hours"`
	Photos      []GooglePhoto   `json:"photos"`
}

// GooglePhoto é a referência a uma foto do Google Maps. O endereço dela expira, então não é guardado.
type GooglePhoto struct {
	Author    string `json:"author"`
	AuthorURL string `json:"author_url"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
}

// Place é um passeio.
type Place struct {
	ID, DestinationID, Slug, Status  string
	DestinationName                  Text
	Name, Kind                       Text
	Neighborhood                     string
	Categories                       []string
	Description, About               Text
	Tips                             TextList
	Geo                              *Point
	DurationMin, DurationMax         int
	BestTime                         string
	FullDay                          bool
	SeasonMonths                     []int
	PeriodFit                        map[string]Fit
	Alternatives                     []string
	Popularity                       int
	WikipediaTitle, WikidataID       string
	Sources                          Sources
	TranslationSample                bool
	Photos                           []Photo
	RatingAvg                        *float64
	RatingCount                      int
	Google                           *GooglePlace
	UpdatedAt                        time.Time
	DistanceM, DestinationDistanceKm float64
}

// ErrInvalid acompanha todo erro de validação.
var ErrInvalid = errors.New("dados inválidos")

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}

// Validate confere o que todo passeio precisa ter, mesmo em rascunho.
func (p Place) Validate() error {
	switch {
	case p.Slug == "":
		return invalid("falta o slug")
	case p.Name.In(PT) == "":
		return invalid("falta o nome")
	case len(p.Categories) == 0 || !subset(p.Categories, Categories):
		return invalid("escolha ao menos uma categoria da lista")
	case p.DurationMin < 1 || p.DurationMax < p.DurationMin || p.DurationMax > 24*60:
		return invalid("duração fora do intervalo")
	case !slices.Contains(BestTimes, p.BestTime):
		return invalid("melhor horário desconhecido")
	case len(p.SeasonMonths) == 0 || !validMonths(p.SeasonMonths):
		return invalid("informe os meses de temporada (1 a 12, sem repetir)")
	case p.Popularity < 0 || p.Popularity > 100:
		return invalid("popularidade vai de 0 a 100")
	case p.Geo != nil && !p.Geo.Valid():
		return invalid("coordenada inválida")
	}
	for _, period := range Periods {
		f, ok := p.PeriodFit[period]
		if !ok || !slices.Contains(FitStatuses, f.Status) {
			return invalid("falta dizer se o passeio cabe no período %s", period)
		}
	}
	return nil
}

// ValidateApproval acrescenta o que só é exigido para publicar.
func (p Place) ValidateApproval() error {
	if err := p.Validate(); err != nil {
		return err
	}
	if p.Geo == nil {
		return invalid("falta a localização no mapa")
	}
	for _, l := range []string{PT, EN} {
		if p.Name[l] == "" || p.Description[l] == "" || p.About[l] == "" || p.Kind[l] == "" {
			return invalid("nome, tipo, descrição e sobre precisam existir em %s", l)
		}
	}
	return nil
}

// Warnings lista o que merece atenção de quem revisa.
func (p Place) Warnings() []string {
	w := []string{}
	switch {
	case p.Geo == nil:
		w = append(w, "geo_missing")
	case !slices.Contains([]string{"wikipedia", "wikidata", SourceGoogle, SourceCuration}, p.Sources["geo"].Source):
		w = append(w, "geo_unverified")
	}
	if p.Geo != nil && p.DestinationDistanceKm > 60 {
		w = append(w, "far_from_city")
	}
	if len(p.Photos) == 0 {
		w = append(w, "no_photos")
	}
	for _, f := range []string{"duration", "best_time", "season", "period_fit", "texts"} {
		if p.Sources[f].Confidence == "low" {
			w = append(w, "low_confidence_"+f)
		}
	}
	for _, l := range []string{EN, ES} {
		if p.Name[l] == "" || p.Description[l] == "" || p.About[l] == "" {
			w = append(w, "missing_translation")
			break
		}
	}
	return w
}

// Travel estima o deslocamento pela linha reta (P-03): a pé até 1,5 km, depois de carro.
func Travel(distanceM float64) (mode string, minutes int) {
	if distanceM <= 1500 {
		return "walk", max(1, int(math.Round(distanceM/80)))
	}
	return "car", int(math.Round(3 + distanceM/1000*3))
}

// Normalize prepara um texto para a busca: minúsculas, sem acento e sem espaço sobrando.
func Normalize(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	out, _, err := transform.String(t, s)
	if err != nil {
		out = s
	}
	return strings.Join(strings.Fields(strings.ToLower(out)), " ")
}

// SearchText junta os nomes de todos os idiomas no formato da busca.
func SearchText(name Text) string {
	var parts []string
	for _, l := range Langs {
		if n := Normalize(name[l]); n != "" && !slices.Contains(parts, n) {
			parts = append(parts, n)
		}
	}
	return strings.Join(parts, " ")
}

// smallWords não distinguem um lugar de outro.
var smallWords = []string{"a", "o", "as", "os", "e", "de", "da", "do", "das", "dos", "em", "the", "of", "and", "at", "la", "el", "los", "las", "del", "y", "di", "du", "le", "les"}

// SameName diz se dois nomes parecem ser do mesmo lugar: mais da metade das palavras do menor
// aparece no outro. "Praia de Ipanema" é "Ipanema"; "Parque da Cidade" não é "Parque Municipal".
func SameName(a, b string) bool {
	words := func(s string) []string {
		var out []string
		for _, w := range strings.Split(Slug(s), "-") {
			if w != "" && !slices.Contains(smallWords, w) && !slices.Contains(out, w) {
				out = append(out, w)
			}
		}
		return out
	}
	short, long := words(a), words(b)
	if len(short) > len(long) {
		short, long = long, short
	}
	common := 0
	for _, w := range short {
		if slices.Contains(long, w) {
			common++
		}
	}
	return common*2 > len(short)
}

// Slug transforma um nome em identificador de URL.
func Slug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range Normalize(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
			continue
		}
		dash = true
	}
	return b.String()
}

func subset(in, of []string) bool {
	for i, v := range in {
		if !slices.Contains(of, v) || slices.Contains(in[:i], v) {
			return false
		}
	}
	return true
}

func validMonths(ms []int) bool {
	for i, m := range ms {
		if m < 1 || m > 12 || slices.Contains(ms[:i], m) {
			return false
		}
	}
	return true
}
