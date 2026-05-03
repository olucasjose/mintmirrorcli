package mirror

import (
	"fmt"
	"sort"
	"sync"
)

// RunRealtimeBenchmark faz a filtragem inicial rápida e depois o teste de velocidade sequencial
func RunRealtimeBenchmark(urls []string, tester *HTTPTester) []Result {
	fmt.Printf("   [1/2] Verificando integridade e idade de %d espelhos...\n", len(urls))
	
	var validUrls []string
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Fase 1: HEAD concorrente apenas para checar status e idade (muito leve)
	for _, u := range urls {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()
			if err := tester.CheckAge(url); err == nil {
				mu.Lock()
				validUrls = append(validUrls, url)
				mu.Unlock()
			}
		}(u)
	}
	wg.Wait()

	fmt.Printf("   [2/2] Testando velocidade real de %d espelhos válidos (sequencial)...\n", len(validUrls))
	
	// Fase 2: GET sequencial para não engasgar a rede (pesado)
	var results []Result
	for i, url := range validUrls {
		fmt.Printf("   -> Testando (%d/%d): %s... ", i+1, len(validUrls), url)
		res := tester.Benchmark(url)
		if res.Valid {
			speedMB := res.Speed / 1024 / 1024
			fmt.Printf("ok! (%.2f MB/s)\n", speedMB)
		} else {
			fmt.Printf("falhou.\n")
		}
		results = append(results, res)
	}

	// Ordena do mais rápido para o mais lento
	sort.Slice(results, func(i, j int) bool {
		return results[i].Speed > results[j].Speed
	})

	return results
}
