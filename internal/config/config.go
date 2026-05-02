package config

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// Config armazena os dados vitais para a CLI extraídos do mintsources.conf
type Config struct {
	Codename      string
	BaseCodename  string
	MintDefault   string
	BaseDefault   string
	MintMirrors   []string
	BaseMirrors   []string
}

// GetOSCodename lê /etc/os-release e extrai o VERSION_CODENAME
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

// ParseMintConfig lê o mintsources.conf. 
// Recebe um io.Reader para permitir testes unitários isolados do disco.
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

	// Lê as URLs dos arquivos extraídos
	if mintMirrorListPath != "" {
		cfg.MintMirrors = parseMirrorList(mintMirrorListPath)
	}
	if baseMirrorListPath != "" {
		cfg.BaseMirrors = parseMirrorList(baseMirrorListPath)
	}

	return cfg, nil
}

// parseMirrorList lê as URLs dos arquivos de lista, como faz o mintSources.py
func parseMirrorList(path string) []string {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()

	var urls []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Ignora comentários de localização e ubuntu-ports
		if line == "" || strings.HasPrefix(line, "#LOC:") || strings.Contains(line, "ubuntu-ports") {
			continue
		}
		
		// A URL é a primeira coluna
		parts := strings.Fields(line)
		if len(parts) > 0 {
			url := strings.TrimRight(parts[0], "/")
			urls = append(urls, url)
		}
	}
	return urls
}
