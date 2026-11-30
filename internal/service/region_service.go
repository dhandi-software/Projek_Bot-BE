package service

import (
	"sort"
	"strings"

	"github.com/pariz/gountries"
)

type CountryItem struct {
	Name string `json:"name"`
	Code string `json:"code"`
	Flag string `json:"flag"`
}

type StateItem struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type RegionService interface {
	GetCountries(search string) []CountryItem
	GetStates(countryName string, search string) []StateItem
}

type regionService struct {
	query *gountries.Query
}

func NewRegionService() RegionService {
	return &regionService{
		query: gountries.New(),
	}
}

func countryCodeToEmoji(code string) string {
	if len(code) != 2 {
		return ""
	}
	code = strings.ToUpper(code)
	return string([]rune{rune(code[0]) - 'A' + 0x1F1E6, rune(code[1]) - 'A' + 0x1F1E6})
}

var fallbackStates = map[string][]string{
	"indonesia": {
		"Aceh", "Bali", "Banten", "Bengkulu", "DI Yogyakarta", "DKI Jakarta",
		"Gorontalo", "Jambi", "Jawa Barat", "Jawa Tengah", "Jawa Timur",
		"Kalimantan Barat", "Kalimantan Selatan", "Kalimantan Tengah", "Kalimantan Timur", "Kalimantan Utara",
		"Kepulauan Bangka Belitung", "Kepulauan Riau", "Lampung", "Maluku", "Maluku Utara",
		"Nusa Tenggara Barat", "Nusa Tenggara Timur", "Papua", "Papua Barat", "Papua Barat Daya",
		"Papua Pegunungan", "Papua Selatan", "Papua Tengah", "Riau", "Sulawesi Barat",
		"Sulawesi Selatan", "Sulawesi Tengah", "Sulawesi Tenggara", "Sulawesi Utara",
		"Sumatera Barat", "Sumatera Selatan", "Sumatera Utara",
	},
	"singapore": {
		"Central Region", "East Region", "North Region", "North-East Region", "West Region",
	},
	"malaysia": {
		"Johor", "Kedah", "Kelantan", "Kuala Lumpur", "Labuan", "Melaka", "Negeri Sembilan",
		"Pahang", "Penang", "Perak", "Perlis", "Putrajaya", "Sabah", "Sarawak", "Selangor", "Terengganu",
	},
}

func (s *regionService) GetCountries(search string) []CountryItem {
	countriesMap := s.query.FindAllCountries()
	searchClean := strings.ToLower(strings.TrimSpace(search))

	var list []CountryItem
	for _, c := range countriesMap {
		name := c.Name.Common
		if searchClean == "" || strings.Contains(strings.ToLower(name), searchClean) {
			list = append(list, CountryItem{
				Name: name,
				Code: c.Alpha2,
				Flag: countryCodeToEmoji(c.Alpha2),
			})
		}
	}

	sort.Slice(list, func(i, j int) bool {
		if searchClean == "" {
			if list[i].Name == "Indonesia" {
				return true
			}
			if list[j].Name == "Indonesia" {
				return false
			}
		}
		return list[i].Name < list[j].Name
	})

	return list
}

func (s *regionService) GetStates(countryName string, search string) []StateItem {
	countryClean := strings.TrimSpace(countryName)
	if countryClean == "" {
		return []StateItem{}
	}

	searchClean := strings.ToLower(strings.TrimSpace(search))
	countryKey := strings.ToLower(countryClean)

	stateMap := make(map[string]string)

	c, err := s.query.FindCountryByName(countryClean)
	if err == nil {
		for _, sub := range c.SubDivisions() {
			name := sub.Name
			if name != "" {
				stateMap[name] = sub.Code
			}
		}
	}

	if fallback, ok := fallbackStates[countryKey]; ok {
		for _, name := range fallback {
			if _, exists := stateMap[name]; !exists {
				stateMap[name] = ""
			}
		}
	}

	var list []StateItem
	for name, code := range stateMap {
		if searchClean == "" || strings.Contains(strings.ToLower(name), searchClean) {
			list = append(list, StateItem{
				Name: name,
				Code: code,
			})
		}
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].Name < list[j].Name
	})

	return list
}

