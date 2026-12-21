package sources

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"

	"bora/services/api/internal/modules/catalog/internal/domain"
)

// ListedCity é uma cidade da lista do GeoNames (CC BY 4.0), que alimenta a busca sob demanda.
type ListedCity struct {
	Slug, Name, CountryCode string
	Region                  string // nome do estado sem acento, em minúsculas; vazio se não houver
	Geo                     domain.Point
	Popularity              int
	Names                   []string // sem acento e em minúsculas, o principal primeiro
}

// notCities são bairros e lugares abandonados, históricos ou destruídos.
var notCities = []string{"PPLX", "PPLQ", "PPLH", "PPLW", "PPLCH"}

// maxOtherNames limita os nomes em outras línguas que entram na busca ("munique", "florenca").
const maxOtherNames = 12

// ReadCities lê o arquivo citiesNNNN.txt e o admin1CodesASCII.txt do GeoNames.
func ReadCities(cities, admin1 io.Reader) ([]ListedCity, error) {
	regions := map[string]string{} // "BR.27" → "sao paulo"
	err := eachRow(admin1, 3, func(f []string) error {
		regions[f[0]] = domain.Normalize(f[2])
		return nil
	})
	if err != nil {
		return nil, err
	}
	var out []ListedCity
	err = eachRow(cities, 15, func(f []string) error {
		if slices.Contains(notCities, f[7]) {
			return nil
		}
		lat, errLat := strconv.ParseFloat(f[4], 64)
		lng, errLng := strconv.ParseFloat(f[5], 64)
		people, errPeople := strconv.Atoi(f[14])
		if errLat != nil || errLng != nil || errPeople != nil {
			return fmt.Errorf("linha ilegível: %s %s", f[0], f[1])
		}
		out = append(out, ListedCity{
			// O número do GeoNames separa cidades de mesmo nome e faz a importação poder repetir.
			Slug: domain.Slug(f[2]) + "-" + f[0], Name: f[1], CountryCode: f[8], Region: regions[f[8]+"."+f[10]],
			Geo: domain.Point{Lat: lat, Lng: lng}, Popularity: popularity(people), Names: searchNames(f[1], f[2], f[3]),
		})
		return nil
	})
	return out, err
}

func eachRow(r io.Reader, columns int, do func([]string) error) error {
	s := bufio.NewScanner(r)
	s.Buffer(nil, 1<<20)
	for s.Scan() {
		f := strings.Split(s.Text(), "\t")
		if len(f) < columns {
			return fmt.Errorf("o arquivo não parece do GeoNames: %d colunas", len(f))
		}
		if err := do(f); err != nil {
			return err
		}
	}
	return s.Err()
}

// popularity vai de 1 a 40, pela população: fica abaixo das cidades escolhidas à mão, para a busca
// mostrar Roma antes de uma cidade grande e pouco visitada de nome parecido.
func popularity(people int) int {
	return min(max(int(math.Round((math.Log10(float64(max(people, 1)))-3)*10)), 1), 40)
}

func searchNames(name, ascii, others string) []string {
	out := []string{domain.Normalize(name)}
	for i, n := range append([]string{ascii}, strings.Split(others, ",")...) {
		n = domain.Normalize(n)
		latin := !strings.ContainsFunc(n, func(r rune) bool { return (r < 'a' || r > 'z') && r != ' ' && r != '-' && r != '\'' })
		if i > 0 && len(n) < 4 || n == "" || !latin || slices.Contains(out, n) || len(out) > maxOtherNames {
			continue // siglas de aeroporto atrapalham a busca por prefixo
		}
		out = append(out, n)
	}
	return out
}
