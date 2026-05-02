package mirror

import (
	"testing"
)

// mockTester simula a velocidade de download sem acessar a rede
type mockTester struct {
	speeds map[string]float64
}

func (m *mockTester) Test(url string) Result {
	speed, ok := m.speeds[url]
	if !ok {
		return Result{URL: url, Valid: false, Speed: -1} // Mirror falho
	}
	return Result{URL: url, Valid: true, Speed: speed}
}

func TestRunPool(t *testing.T) {
	tester := &mockTester{
		speeds: map[string]float64{
			"http://mirror1.com": 1024,    // 1 KB/s
			"http://mirror2.com": 5048576, // ~5 MB/s (O mais rápido)
			"http://mirror3.com": 2048,    // 2 KB/s
		},
	}

	urls := []string{
		"http://mirror1.com",
		"http://mirror2.com",
		"http://mirror3.com",
		"http://badmirror.com", // Não existe no mock map, vai falhar
	}

	results := RunPool(urls, tester, 2)

	if len(results) != 4 {
		t.Fatalf("esperava 4 resultados, obteve %d", len(results))
	}

	// O primeiro item após o Sort deve ser o mais rápido
	if results[0].URL != "http://mirror2.com" {
		t.Errorf("esperava mirror2.com em 1º, obteve %s", results[0].URL)
	}

	// Verifica se a ordenação (descendente) está matemática e rigidamente correta
	if results[0].Speed < results[1].Speed || results[1].Speed < results[2].Speed {
		t.Errorf("os resultados não estão ordenados corretamente de forma descendente")
	}

	// Verifica se o inválido foi jogado para o final com erro/velocidade -1
	if results[3].URL != "http://badmirror.com" || results[3].Valid != false {
		t.Errorf("esperava badmirror.com como inválido na última posição")
	}
}
