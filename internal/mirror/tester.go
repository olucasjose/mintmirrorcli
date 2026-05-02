package mirror

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Result representa o resultado do teste de um mirror
type Result struct {
	URL   string
	Speed float64 // bytes per second
	Valid bool
	Err   error
}

// Tester define a interface para permitir injeção de dependência e mocks
type Tester interface {
	Test(url string) Result
}

// HTTPTester implementa Tester fazendo requisições reais
type HTTPTester struct {
	Client         *http.Client
	Codename       string
	IsBase         bool
	MaxAgeDays     int
	DefaultLastMod time.Time
	HasDefaultTime bool
}

// NewHTTPTester cria uma instância configurada do testador
func NewHTTPTester(codename string, isBase bool, defaultLastMod time.Time, hasDefaultTime bool) *HTTPTester {
	maxAge := 2
	if isBase {
		maxAge = 14
	}
	return &HTTPTester{
		Client: &http.Client{
			Timeout: 20 * time.Second, // Timeout global idêntico ao script Python
		},
		Codename:       codename,
		IsBase:         isBase,
		MaxAgeDays:     maxAge,
		DefaultLastMod: defaultLastMod,
		HasDefaultTime: hasDefaultTime,
	}
}

func (t *HTTPTester) Test(url string) Result {
	res := Result{URL: url, Speed: 0, Valid: false}

	tsURL := fmt.Sprintf("%s/db/version", url)
	dlURL := fmt.Sprintf("%s/dists/%s/main/Contents-amd64.gz", url, t.Codename)

	if t.IsBase {
		tsURL = fmt.Sprintf("%s/ls-lR.gz", url)
		dlURL = fmt.Sprintf("%s/dists/%s/main/binary-amd64/Packages.gz", url, t.Codename)
	}

	// 1. Validação de atualização (Timestamp / Idade)
	if t.HasDefaultTime {
		req, err := http.NewRequest("HEAD", tsURL, nil)
		if err != nil {
			res.Err = err
			return res
		}
		
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		req = req.WithContext(ctx)

		resp, err := t.Client.Do(req)
		if err != nil {
			res.Err = err
			return res
		}
		resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 400 {
			lastModHeader := resp.Header.Get("Last-Modified")
			if lastModHeader != "" {
				mirrorTime, err := http.ParseTime(lastModHeader)
				if err == nil {
					diffDays := int(t.DefaultLastMod.Sub(mirrorTime).Hours() / 24)
					if diffDays > t.MaxAgeDays {
						res.Speed = -1 // Sinaliza espelho obsoleto
						res.Err = fmt.Errorf("obsoleto por %d dias", diffDays)
						return res
					}
				}
			}
		}
	}

	// 2. Teste de Velocidade
	req, err := http.NewRequest("GET", dlURL, nil)
	if err != nil {
		res.Err = err
		return res
	}
	ctx, cancelDL := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelDL()
	req = req.WithContext(ctx)

	start := time.Now()
	resp, err := t.Client.Do(req)
	if err != nil {
		res.Err = err
		return res
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		res.Err = fmt.Errorf("status %d", resp.StatusCode)
		return res
	}

	written, _ := io.Copy(io.Discard, resp.Body)
	duration := time.Since(start).Seconds()

	if duration > 0 && written > 0 {
		res.Speed = float64(written) / duration
		res.Valid = true
	}

	return res
}

// GetLastModified busca a data de modificação do mirror padrão (referência)
func GetLastModified(url string) (time.Time, bool) {
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest("HEAD", url, nil)
	if err != nil {
		return time.Time{}, false
	}
	resp, err := client.Do(req)
	if err != nil {
		return time.Time{}, false
	}
	defer resp.Body.Close()

	lastMod := resp.Header.Get("Last-Modified")
	if lastMod == "" {
		return time.Time{}, false
	}
	parsed, err := http.ParseTime(lastMod)
	if err != nil {
		return time.Time{}, false
	}
	return parsed, true
}
