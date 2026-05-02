package mirror

import (
	"sort"
	"sync"
)

// RunPool executa os testes de forma concorrente e retorna o ranking ordenado por velocidade
func RunPool(urls []string, tester Tester, concurrency int) []Result {
	var wg sync.WaitGroup
	jobs := make(chan string, len(urls))
	results := make(chan Result, len(urls))

	// Inicia os workers
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for url := range jobs {
				results <- tester.Test(url)
			}
		}()
	}

	// Envia os URLs (jobs) para o pool
	for _, url := range urls {
		jobs <- url
	}
	close(jobs)

	// Aguarda conclusão no background para fechar o canal
	go func() {
		wg.Wait()
		close(results)
	}()

	// Coleta resultados
	var finalResults []Result
	for res := range results {
		finalResults = append(finalResults, res)
	}

	// Ordena do mais rápido para o mais lento
	sort.Slice(finalResults, func(i, j int) bool {
		return finalResults[i].Speed > finalResults[j].Speed
	})

	return finalResults
}
