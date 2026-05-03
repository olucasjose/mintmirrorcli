package mirror

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Result struct {
	URL   string
	Speed float64
	Valid bool
	Err   error
}

type HTTPTester struct {
	Client         *http.Client
	Codename       string
	IsBase         bool
	MaxAgeDays     int
	DefaultLastMod time.Time
	HasDefaultTime bool
}

func NewHTTPTester(codename string, isBase bool, defaultLastMod time.Time, hasDefaultTime bool) *HTTPTester {
	maxAge := 2
	if isBase {
		maxAge = 14
	}
	return &HTTPTester{
		Client:         &http.Client{Timeout: 10 * time.Second},
		Codename:       codename,
		IsBase:         isBase,
		MaxAgeDays:     maxAge,
		DefaultLastMod: defaultLastMod,
		HasDefaultTime: hasDefaultTime,
	}
}

// CheckAge apenas valida se o mirror responde e está atualizado via HTTP HEAD
func (t *HTTPTester) CheckAge(url string) error {
	if !t.HasDefaultTime {
		return nil
	}
	tsURL := fmt.Sprintf("%s/db/version", url)
	if t.IsBase {
		tsURL = fmt.Sprintf("%s/ls-lR.gz", url)
	}

	req, err := http.NewRequest("HEAD", tsURL, nil)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req = req.WithContext(ctx)

	resp, err := t.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return fmt.Errorf("status %d", resp.StatusCode)
	}

	lastModHeader := resp.Header.Get("Last-Modified")
	if lastModHeader != "" {
		mirrorTime, err := http.ParseTime(lastModHeader)
		if err == nil {
			diffDays := int(t.DefaultLastMod.Sub(mirrorTime).Hours() / 24)
			if diffDays > t.MaxAgeDays {
				return fmt.Errorf("obsoleto")
			}
		}
	}
	return nil
}

// Benchmark mede a banda real baixando o gzip sequencialmente
func (t *HTTPTester) Benchmark(url string) Result {
	res := Result{URL: url, Valid: false}
	dlURL := fmt.Sprintf("%s/dists/%s/main/Contents-amd64.gz", url, t.Codename)
	if t.IsBase {
		dlURL = fmt.Sprintf("%s/dists/%s/main/binary-amd64/Packages.gz", url, t.Codename)
	}

	req, err := http.NewRequest("GET", dlURL, nil)
	if err != nil {
		res.Err = err
		return res
	}

	ctx, cancelDL := context.WithTimeout(context.Background(), 10*time.Second)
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
	} else {
		res.Err = fmt.Errorf("zero bytes")
	}

	return res
}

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
