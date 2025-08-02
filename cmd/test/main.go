package main

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

func main() {
	baseURL := "http://localhost:8080"

	fmt.Println("=== Testando Rate Limiter ===")
	fmt.Println()

	// Teste 1: Limitação por IP
	fmt.Println("1. Testando limitação por IP (limite padrão: 10 req/s)")
	testIPRateLimit(baseURL)

	time.Sleep(2 * time.Second)
	fmt.Println()

	// Teste 2: Limitação por Token
	fmt.Println("2. Testando limitação por Token (abc123: 100 req/s)")
	testTokenRateLimit(baseURL, "abc123")

	time.Sleep(2 * time.Second)
	fmt.Println()

	// Teste 3: Limitação por Token diferente
	fmt.Println("3. Testando limitação por Token (def456: 50 req/s)")
	testTokenRateLimit(baseURL, "def456")

	time.Sleep(2 * time.Second)
	fmt.Println()

	// Teste 4: Teste de concorrência
	fmt.Println("4. Testando requisições concorrentes")
	testConcurrentRequests(baseURL)
}

func testIPRateLimit(baseURL string) {
	fmt.Println("Enviando 15 requisições rapidamente...")

	successCount := 0
	blockedCount := 0

	for i := 1; i <= 15; i++ {
		resp, err := http.Get(baseURL + "/")
		if err != nil {
			fmt.Printf("Erro na requisição %d: %v\n", i, err)
			continue
		}

		if resp.StatusCode == 200 {
			successCount++
			fmt.Printf("Requisição %d: ✅ Permitida (200)\n", i)
		} else if resp.StatusCode == 429 {
			blockedCount++
			fmt.Printf("Requisição %d: ❌ Bloqueada (429)\n", i)
		} else {
			fmt.Printf("Requisição %d: Status %d\n", i, resp.StatusCode)
		}

		resp.Body.Close()
		time.Sleep(50 * time.Millisecond) // Pequeno delay
	}

	fmt.Printf("Resultado: %d permitidas, %d bloqueadas\n", successCount, blockedCount)
}

func testTokenRateLimit(baseURL, token string) {
	fmt.Printf("Enviando 15 requisições com token '%s'...\n", token)

	successCount := 0
	blockedCount := 0

	for i := 1; i <= 15; i++ {
		client := &http.Client{}
		req, _ := http.NewRequest("GET", baseURL+"/", nil)
		req.Header.Set("API_KEY", token)

		resp, err := client.Do(req)
		if err != nil {
			fmt.Printf("Erro na requisição %d: %v\n", i, err)
			continue
		}

		if resp.StatusCode == 200 {
			successCount++
			fmt.Printf("Requisição %d: ✅ Permitida (200)\n", i)
		} else if resp.StatusCode == 429 {
			blockedCount++
			fmt.Printf("Requisição %d: ❌ Bloqueada (429)\n", i)
			// Lê a mensagem de erro
			body, _ := io.ReadAll(resp.Body)
			fmt.Printf("  Mensagem: %s\n", string(body))
		}

		resp.Body.Close()
		time.Sleep(50 * time.Millisecond)
	}

	fmt.Printf("Resultado: %d permitidas, %d bloqueadas\n", successCount, blockedCount)
}

func testConcurrentRequests(baseURL string) {
	fmt.Println("Enviando 20 requisições concorrentes...")

	var wg sync.WaitGroup
	var mu sync.Mutex
	successCount := 0
	blockedCount := 0

	for i := 1; i <= 20; i++ {
		wg.Add(1)
		go func(reqNum int) {
			defer wg.Done()

			resp, err := http.Get(baseURL + "/")
			if err != nil {
				fmt.Printf("Erro na requisição %d: %v\n", reqNum, err)
				return
			}
			defer resp.Body.Close()

			mu.Lock()
			if resp.StatusCode == 200 {
				successCount++
				fmt.Printf("Requisição %d: ✅ Permitida (200)\n", reqNum)
			} else if resp.StatusCode == 429 {
				blockedCount++
				fmt.Printf("Requisição %d: ❌ Bloqueada (429)\n", reqNum)
			}
			mu.Unlock()
		}(i)
	}

	wg.Wait()
	fmt.Printf("Resultado concorrente: %d permitidas, %d bloqueadas\n", successCount, blockedCount)
}
