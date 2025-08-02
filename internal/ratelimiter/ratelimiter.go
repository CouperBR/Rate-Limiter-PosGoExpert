package ratelimiter

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"rate-limiter/internal/config"
	"rate-limiter/internal/storage"
)

type RateLimiter struct {
	storage storage.Storage
	config  *config.Config
}

func NewRateLimiter(storage storage.Storage, config *config.Config) *RateLimiter {
	return &RateLimiter{
		storage: storage,
		config:  config,
	}
}

// CheckRateLimit verifica se a requisição deve ser limitada
func (rl *RateLimiter) CheckRateLimit(ctx context.Context, clientIP, token string) (bool, error) {
	var key string
	var rateLimit int
	var blockDuration time.Duration

	// Prioriza token sobre IP se token estiver presente
	if token != "" {
		key = fmt.Sprintf("token:%s", token)
		rateLimit, blockDuration = rl.config.GetRateLimitForToken(token)
	} else {
		key = fmt.Sprintf("ip:%s", clientIP)
		rateLimit = rl.config.RateLimitPerSecond
		blockDuration = time.Duration(rl.config.BlockTimeSeconds) * time.Second
	}

	// Verifica se está bloqueado
	blocked, err := rl.storage.IsBlocked(ctx, key)
	if err != nil {
		return false, fmt.Errorf("erro ao verificar bloqueio: %w", err)
	}

	if blocked {
		return false, nil // Bloqueado
	}

	// Incrementa contador
	currentCount, err := rl.storage.Increment(ctx, key, time.Second)
	if err != nil {
		return false, fmt.Errorf("erro ao incrementar contador: %w", err)
	}

	// Verifica se excedeu o limite
	if currentCount > int64(rateLimit) {
		// Bloqueia por determinado tempo
		err = rl.storage.Block(ctx, key, blockDuration)
		if err != nil {
			return false, fmt.Errorf("erro ao bloquear: %w", err)
		}
		return false, nil // Limite excedido
	}

	return true, nil // Permitido
}

// extractToken extrai o token do header API_KEY
func extractToken(r *http.Request) string {
	return r.Header.Get("API_KEY")
}

// getClientIP extrai o IP do cliente da requisição
func getClientIP(r *http.Request) string {
	// Verifica headers de proxy
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		// Pega o primeiro IP da lista
		if ip := net.ParseIP(forwarded); ip != nil {
			return forwarded
		}
	}

	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		if ip := net.ParseIP(realIP); ip != nil {
			return realIP
		}
	}

	// Fallback para RemoteAddr
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// Middleware retorna o middleware HTTP do rate limiter
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		clientIP := getClientIP(r)
		token := extractToken(r)

		allowed, err := rl.CheckRateLimit(ctx, clientIP, token)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		if !allowed {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"error": "you have reached the maximum number of requests or actions allowed within a certain time frame"}`))
			return
		}

		next.ServeHTTP(w, r)
	})
}
