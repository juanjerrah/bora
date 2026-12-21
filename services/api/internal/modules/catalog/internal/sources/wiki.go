// Package sources busca os fatos e as fotos do catálogo em serviços públicos.
package sources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"bora/services/api/internal/modules/catalog/internal/domain"
)

const maxResponse = 8 << 20

// Client fala com as APIs. As URLs são campos para os testes apontarem para um servidor local.
type Client struct {
	HTTP      *http.Client
	UserAgent string

	WikipediaURL, WikidataURL, CommonsURL string
	UnsplashURL, PexelsURL                string
	UnsplashKey, PexelsKey                string

	pace    pacer
	backoff time.Duration // pausa quando o servidor pede calma sem dizer quanto
}

// New cria o cliente com os endereços públicos. Banco de fotos sem chave fica desligado.
func New(userAgent, unsplashKey, pexelsKey string) *Client {
	return &Client{
		HTTP: &http.Client{Timeout: 30 * time.Second}, UserAgent: userAgent,
		WikipediaURL: "https://en.wikipedia.org/w/api.php",
		WikidataURL:  "https://www.wikidata.org/w/api.php",
		CommonsURL:   "https://commons.wikimedia.org/w/api.php",
		UnsplashURL:  "https://api.unsplash.com", PexelsURL: "https://api.pexels.com",
		UnsplashKey: unsplashKey, PexelsKey: pexelsKey,
		pace: pacer{interval: 500 * time.Millisecond}, backoff: 15 * time.Second,
	}
}

// Article é o que a Wikipedia sabe de um lugar.
type Article struct {
	Title, WikidataID, Extract string
	Geo                        *domain.Point
	GeoSource                  string // "wikipedia" ou "wikidata"
}

const maxExtract = 1200

// wikidataItem reconhece um item do Wikidata no lugar do título: muito lugar tem item, com
// coordenada e foto, mas não tem artigo em inglês.
var wikidataItem = regexp.MustCompile(`^Q[1-9][0-9]*$`)

// Articles busca os artigos pelo título em inglês, seguindo redirecionamentos, ou pelo item do
// Wikidata (Q123). O que não existe ou é página de desambiguação fica fora do mapa.
func (c *Client) Articles(ctx context.Context, titles []string) (map[string]Article, error) {
	out := map[string]Article{}
	var names, items []string
	for _, t := range titles {
		if wikidataItem.MatchString(t) {
			items = append(items, t)
		} else {
			names = append(names, t)
		}
	}
	if err := c.items(ctx, items, out); err != nil {
		return nil, err
	}
	for chunk := range slices.Chunk(names, 20) { // limite da API para trechos
		var res struct {
			Query struct {
				Normalized, Redirects []struct{ From, To string }
				Pages                 []struct {
					Title, Extract string
					Missing        bool
					Coordinates    []struct{ Lat, Lon float64 }
					PageProps      map[string]string
				}
			}
		}
		err := c.get(ctx, c.WikipediaURL, url.Values{
			"action": {"query"}, "format": {"json"}, "formatversion": {"2"}, "redirects": {"1"},
			"prop": {"pageprops|coordinates|extracts"}, "ppprop": {"wikibase_item|disambiguation"},
			"exintro": {"1"}, "explaintext": {"1"}, "exlimit": {"max"}, "colimit": {"max"},
			"titles": {strings.Join(chunk, "|")},
		}, nil, &res)
		if err != nil {
			return nil, err
		}
		next := map[string]string{}
		for _, r := range append(res.Query.Normalized, res.Query.Redirects...) {
			next[r.From] = r.To
		}
		pages := map[string]Article{}
		for _, p := range res.Query.Pages {
			if _, ambiguous := p.PageProps["disambiguation"]; p.Missing || ambiguous {
				continue
			}
			a := Article{Title: p.Title, WikidataID: p.PageProps["wikibase_item"], Extract: cut(p.Extract, maxExtract)}
			if len(p.Coordinates) > 0 {
				a.Geo = &domain.Point{Lat: p.Coordinates[0].Lat, Lng: p.Coordinates[0].Lon}
				a.GeoSource = "wikipedia"
			}
			pages[p.Title] = a
		}
		for _, t := range chunk {
			final := t
			for range 3 { // normalização + redirecionamento; o limite evita ciclo
				if to, ok := next[final]; ok {
					final = to
				}
			}
			if a, ok := pages[final]; ok {
				out[t] = a
			}
		}
	}
	return out, c.fillGeo(ctx, out)
}

// items põe em out os itens do Wikidata que existem.
func (c *Client) items(ctx context.Context, ids []string, out map[string]Article) error {
	for chunk := range slices.Chunk(ids, 50) { // limite da API
		found, err := c.entities(ctx, chunk)
		if err != nil {
			return err
		}
		for _, id := range chunk {
			e, ok := found[id]
			if !ok || e.Missing != nil {
				continue
			}
			a := Article{Title: e.SiteLinks["enwiki"].Title, WikidataID: id}
			if a.Geo = e.geo(); a.Geo != nil {
				a.GeoSource = "wikidata"
			}
			out[id] = a
		}
	}
	return nil
}

type entity struct {
	Missing   *string // presente, e vazio, quando o item não existe
	SiteLinks map[string]struct{ Title string }
	Claims    map[string][]struct {
		MainSnak struct {
			DataValue struct{ Value json.RawMessage }
		}
	}
}

// claim lê em v o primeiro valor da propriedade; false se não houver.
func (e entity) claim(property string, v any) bool {
	for _, cl := range e.Claims[property] {
		if json.Unmarshal(cl.MainSnak.DataValue.Value, v) == nil {
			return true
		}
	}
	return false
}

// geo é a coordenada do item, se houver.
func (e entity) geo() *domain.Point {
	var at struct{ Latitude, Longitude float64 }
	if !e.claim("P625", &at) {
		return nil
	}
	return &domain.Point{Lat: at.Latitude, Lng: at.Longitude}
}

func (c *Client) entities(ctx context.Context, ids []string) (map[string]entity, error) {
	var res struct{ Entities map[string]entity }
	err := c.get(ctx, c.WikidataURL, url.Values{
		"action": {"wbgetentities"}, "ids": {strings.Join(ids, "|")}, "format": {"json"},
		"props": {"claims|sitelinks"}, "sitefilter": {"enwiki"},
	}, nil, &res)
	return res.Entities, err
}

// fillGeo busca no Wikidata a coordenada dos artigos que não a trazem.
func (c *Client) fillGeo(ctx context.Context, articles map[string]Article) error {
	var ids []string
	for _, a := range articles {
		if a.Geo == nil && a.WikidataID != "" {
			ids = append(ids, a.WikidataID)
		}
	}
	for chunk := range slices.Chunk(ids, 50) { // limite da API
		found, err := c.entities(ctx, chunk)
		if err != nil {
			return err
		}
		for title, a := range articles {
			if a.Geo != nil {
				continue
			}
			if a.Geo = found[a.WikidataID].geo(); a.Geo != nil {
				a.GeoSource = "wikidata"
				articles[title] = a
			}
		}
	}
	return nil
}

// PhotoQuery diz de que lugar são as fotos.
type PhotoQuery struct {
	WikidataID string
	Name, City string // em inglês, para os bancos de fotos
	Local      string // nome em português do lugar e da cidade entre aspas, para o Wikimedia
	Limit      int
}

// Photos junta fotos de licença livre. O Wikimedia vem antes porque liga a foto ao lugar
// pelo Wikidata, e só sem nenhuma ligada procura pelo nome exato do lugar e da cidade.
// Unsplash e Pexels buscam por texto solto e completam o que faltar.
func (c *Client) Photos(ctx context.Context, q PhotoQuery) ([]domain.Photo, error) {
	photos, err := c.commons(ctx, q)
	if err == nil && len(photos) == 0 && q.Local != "" {
		photos, err = c.commonsFiles(ctx, url.Values{
			"generator": {"search"}, "gsrnamespace": {"6"}, "gsrlimit": {"20"},
			"gsrsearch": {"filetype:bitmap " + q.Local},
		})
	}
	if err != nil {
		return nil, err
	}
	for _, search := range []func(context.Context, PhotoQuery) ([]domain.Photo, error){c.unsplash, c.pexels} {
		if len(photos) >= q.Limit {
			break
		}
		more, err := search(ctx, q)
		if err != nil {
			return nil, err
		}
		photos = append(photos, more...)
	}
	return photos[:min(q.Limit, len(photos))], nil
}

type commonsPage struct {
	Title     string
	Index     int
	ImageInfo []struct {
		Width, Height            int
		ThumbURL, DescriptionURL string
		Mime                     string
		ExtMetadata              map[string]struct{ Value any }
	}
}

func (c *Client) commons(ctx context.Context, q PhotoQuery) ([]domain.Photo, error) {
	if q.WikidataID == "" {
		return nil, nil
	}
	found, err := c.entities(ctx, []string{q.WikidataID})
	if err != nil {
		return nil, err
	}
	claim := func(p string) (s string) {
		found[q.WikidataID].claim(p, &s)
		return s
	}

	var lookups []url.Values
	if main := claim("P18"); main != "" { // imagem principal do lugar
		lookups = append(lookups, url.Values{"titles": {"File:" + main}})
	}
	lookups = append(lookups, url.Values{ // arquivos marcados como "retrata este lugar"
		"generator": {"search"}, "gsrnamespace": {"6"}, "gsrlimit": {"20"},
		"gsrsearch": {"filetype:bitmap haswbstatement:P180=" + q.WikidataID},
	})
	if cat := claim("P373"); cat != "" { // categoria do lugar no Commons
		lookups = append(lookups, url.Values{
			"generator": {"categorymembers"}, "gcmtitle": {"Category:" + cat}, "gcmtype": {"file"}, "gcmlimit": {"30"},
		})
	}
	var out []domain.Photo
	for _, params := range lookups {
		if len(out) >= q.Limit {
			break
		}
		found, err := c.commonsFiles(ctx, params)
		if err != nil {
			return nil, err
		}
		for _, p := range found {
			if !slices.ContainsFunc(out, func(o domain.Photo) bool { return o.URL == p.URL }) {
				out = append(out, p)
			}
		}
	}
	return out, nil
}

func (c *Client) commonsFiles(ctx context.Context, params url.Values) ([]domain.Photo, error) {
	for k, v := range map[string]string{
		"action": "query", "format": "json", "formatversion": "2", "prop": "imageinfo",
		"iiprop": "url|size|mime|extmetadata", "iiurlwidth": "1280",
		"iiextmetadatafilter": "License|LicenseShortName|LicenseUrl|Artist|Credit|AttributionRequired|Restrictions",
	} {
		params.Set(k, v)
	}
	var res struct {
		Query struct{ Pages []commonsPage }
	}
	if err := c.get(ctx, c.CommonsURL, params, nil, &res); err != nil {
		return nil, err
	}
	slices.SortStableFunc(res.Query.Pages, func(a, b commonsPage) int { return a.Index - b.Index })
	var out []domain.Photo
	for _, p := range res.Query.Pages {
		if photo, ok := commonsPhoto(p); ok {
			out = append(out, photo)
		}
	}
	return out, nil
}

// freeLicense aceita domínio público, CC0, CC BY e CC BY-SA. NC e ND ficam de fora (P-24).
var freeLicense = regexp.MustCompile(`^(cc0|pd|public domain|cc-by(-sa)?-[0-9.]+)`)

func commonsPhoto(p commonsPage) (domain.Photo, bool) {
	if len(p.ImageInfo) == 0 {
		return domain.Photo{}, false
	}
	i := p.ImageInfo[0]
	meta := func(k string) string { s, _ := i.ExtMetadata[k].Value.(string); return s }
	license := strings.ToLower(meta("License"))
	ratio := float64(i.Width) / float64(max(i.Height, 1))
	switch {
	case i.Mime != "image/jpeg", i.Width < 1280, i.Height < 800:
		return domain.Photo{}, false // mapa, desenho ou foto pequena
	case ratio < 0.6 || ratio > 2.4:
		return domain.Photo{}, false // panorâmica não cabe no card
	case !freeLicense.MatchString(license), meta("Restrictions") != "":
		return domain.Photo{}, false
	}
	author := plain(meta("Artist"))
	if author == "" {
		author = plain(meta("Credit"))
	}
	required := !strings.HasPrefix(license, "cc0") && !strings.HasPrefix(license, "pd") && !strings.HasPrefix(license, "public")
	if required && author == "" {
		return domain.Photo{}, false // a licença exige crédito e não há a quem dar
	}
	full, _, _ := strings.Cut(i.ThumbURL, "?")
	return domain.Photo{
		// O Wikimedia só serve larguras fixas; 500 e 1280 estão na lista.
		URL: full, ThumbURL: strings.Replace(full, "/1280px-", "/500px-", 1), PageURL: i.DescriptionURL,
		Width: i.Width, Height: i.Height, Source: "wikimedia", Author: author,
		License: meta("LicenseShortName"), LicenseURL: meta("LicenseUrl"), CreditRequired: required,
	}, true
}

func (c *Client) unsplash(ctx context.Context, q PhotoQuery) ([]domain.Photo, error) {
	if c.UnsplashKey == "" {
		return nil, nil
	}
	var res struct {
		Results []struct {
			Width, Height int
			URLs          struct{ Regular, Small string }
			Links         struct{ HTML string }
			User          struct{ Name string }
		}
	}
	err := c.get(ctx, c.UnsplashURL+"/search/photos", url.Values{
		"query": {q.Name + " " + q.City}, "per_page": {"5"}, "content_filter": {"high"},
	}, http.Header{"Authorization": {"Client-ID " + c.UnsplashKey}, "Accept-Version": {"v1"}}, &res)
	if err != nil {
		return nil, err
	}
	var out []domain.Photo
	for _, r := range res.Results {
		out = append(out, domain.Photo{
			URL: r.URLs.Regular, ThumbURL: r.URLs.Small, PageURL: r.Links.HTML + "?utm_source=bora&utm_medium=referral",
			Width: r.Width, Height: r.Height, Source: "unsplash", Author: r.User.Name,
			// A licença não exige crédito, mas as regras da API exigem.
			License: "Unsplash License", LicenseURL: "https://unsplash.com/license", CreditRequired: true,
		})
	}
	return out, nil
}

func (c *Client) pexels(ctx context.Context, q PhotoQuery) ([]domain.Photo, error) {
	if c.PexelsKey == "" {
		return nil, nil
	}
	var res struct {
		Photos []struct {
			Width, Height     int
			URL, Photographer string
			Src               struct{ Large2x, Medium string }
		}
	}
	err := c.get(ctx, c.PexelsURL+"/v1/search", url.Values{"query": {q.Name + " " + q.City}, "per_page": {"5"}},
		http.Header{"Authorization": {c.PexelsKey}}, &res)
	if err != nil {
		return nil, err
	}
	var out []domain.Photo
	for _, r := range res.Photos {
		out = append(out, domain.Photo{
			URL: r.Src.Large2x, ThumbURL: r.Src.Medium, PageURL: r.URL, Width: r.Width, Height: r.Height,
			Source: "pexels", Author: r.Photographer,
			License: "Pexels License", LicenseURL: "https://www.pexels.com/license/", CreditRequired: true,
		})
	}
	return out, nil
}

// get espera a vez, faz o pedido e lê o JSON em v. Se o servidor pede calma, todos os pedidos a
// ele param e este tenta de novo, sem gastar uma tentativa da tarefa.
func (c *Client) get(ctx context.Context, base string, params url.Values, header http.Header, v any) error {
	for try := 1; ; try++ {
		wait, err := c.try(ctx, base, params, header, v)
		if wait == 0 || try == 5 {
			return err
		}
		c.pace.pause(hostOf(base), wait*time.Duration(try))
	}
}

func hostOf(base string) string {
	u, err := url.Parse(base)
	if err != nil {
		return base
	}
	return u.Host
}

// try faz um pedido. A espera devolvida é diferente de zero quando vale tentar de novo.
func (c *Client) try(ctx context.Context, base string, params url.Values, header http.Header, v any) (time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"?"+params.Encode(), nil)
	if err != nil {
		return 0, err
	}
	for k, vs := range header {
		req.Header[k] = vs
	}
	req.Header.Set("User-Agent", c.UserAgent)
	if err := c.pace.wait(ctx, req.URL.Host); err != nil {
		return 0, err
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		wait, again := busy(res, c.backoff)
		if again {
			wait = max(wait, time.Millisecond)
		}
		return wait, fmt.Errorf("%s respondeu %d", req.URL.Host, res.StatusCode)
	}
	return 0, read(req.URL.Host, res.Body, v)
}

func read(host string, from io.Reader, v any) error {
	body, err := io.ReadAll(io.LimitReader(from, maxResponse))
	if err != nil {
		return err
	}
	// As APIs do Wikimedia respondem 200 também quando recusam o pedido.
	var failure struct{ Error *struct{ Code, Info string } }
	if json.Unmarshal(body, &failure) == nil && failure.Error != nil {
		return errors.New(host + ": " + failure.Error.Code + ": " + failure.Error.Info)
	}
	return json.Unmarshal(body, v)
}

var tags = regexp.MustCompile(`<[^>]*>`)

// plain tira o HTML do nome do autor.
func plain(s string) string {
	return cut(strings.Join(strings.Fields(html.UnescapeString(tags.ReplaceAllString(s, " "))), " "), 120)
}

// cut encurta sem partir uma letra ao meio.
func cut(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n])) + "…"
}
