package geo

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"
)

type IPResponse struct {
	CountryCode string `json:"country_code"`
}

type Country struct {
	CCA2   string `json:"cca2"`
	Region string `json:"region"`
}

// GetUserCountry tenta buscar o país via IP. Se falhar, faz fallback para a variável de ambiente LANG.
func GetUserCountry() string {
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("https://api.ip2location.io")
	if err == nil {
		defer resp.Body.Close()
		var ipRes IPResponse
		if json.NewDecoder(resp.Body).Decode(&ipRes) == nil && ipRes.CountryCode != "" && ipRes.CountryCode != "None" {
			return ipRes.CountryCode
		}
	}

	// Fallback LANG (Ex: pt_BR.UTF-8 -> BR)
	lang := os.Getenv("LANG")
	parts := strings.Split(lang, ".")
	if len(parts) > 0 {
		loc := strings.Split(parts[0], "_")
		if len(loc) == 2 {
			return loc[1]
		}
	}
	return "US"
}

// GetCountriesInSameRegion extrai os países da mesma região usando o banco do Linux Mint
func GetCountriesInSameRegion(userCountryCode string) []string {
	data, err := os.ReadFile("/usr/lib/linuxmint/mintSources/countries.json")
	if err != nil {
		return []string{userCountryCode}
	}

	var countries []Country
	if err := json.Unmarshal(data, &countries); err != nil {
		return []string{userCountryCode}
	}

	var userRegion string
	for _, c := range countries {
		if c.CCA2 == userCountryCode {
			userRegion = c.Region
			break
		}
	}

	if userRegion == "" {
		return []string{userCountryCode}
	}

	var regionCodes []string
	for _, c := range countries {
		if c.Region == userRegion {
			regionCodes = append(regionCodes, c.CCA2)
		}
	}
	return regionCodes
}
