package config

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// Mirror representa uma URL de repositório atrelada ao seu país de origem
type Mirror struct {
	URL         string
	CountryCode string
}

// Config armazena os dados vitais extraídos do mintsources.conf
type Config struct {
	Codename      string
	BaseCodename  string
	MintDefault   string
	BaseDefault   string
	MintMirrors   []Mirror
	BaseMirrors   []Mirror
}

func GetOSCodename(reader io.Reader) (string, error) {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "VERSION_CODENAME=") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				return parts[1], nil
			}
		}
	}
	return "", fmt.Errorf("VERSION_CODENAME não encontrado")
}

func ParseMintConfig(reader io.Reader) (*Config, error) {
	cfg := &Config{}
	scanner := bufio.NewScanner(reader)

	var mintMirrorListPath, baseMirrorListPath string

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "[") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key, value := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])

		switch key {
		case "codename":
			cfg.Codename = value
		case "base_codename":
			cfg.BaseCodename = value
		case "default":
			cfg.MintDefault = value
		case "base_default":
			cfg.BaseDefault = value
		case "mirrors":
			mintMirrorListPath = value
		case "base_mirrors":
			baseMirrorListPath = value
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if mintMirrorListPath != "" {
		cfg.MintMirrors = parseMirrorList(mintMirrorListPath)
	}
	if baseMirrorListPath != "" {
		cfg.BaseMirrors = parseMirrorList(baseMirrorListPath)
	}

	return cfg, nil
}

func parseMirrorList(path string) []Mirror {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()

	var mirrors []Mirror
	var currentCountry string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.Contains(line, "ubuntu-ports") {
			continue
		}

		// Captura o país do comentário para aplicar aos próximos mirrors
		if strings.HasPrefix(line, "#LOC:") {
			currentCountry = strings.TrimPrefix(line, "#LOC:")
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		
		parts := strings.Fields(line)
		if len(parts) > 0 {
			url := strings.TrimRight(parts[0], "/")
			mirrors = append(mirrors, Mirror{URL: url, CountryCode: currentCountry})
		}
	}
	return mirrors
}
