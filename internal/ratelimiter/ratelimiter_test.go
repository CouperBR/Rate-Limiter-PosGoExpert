package ratelimiter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"rate-limiter/internal/config"
	"rate-limiter/internal/storage"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRateLimiter_CheckRateLimit_IP(t *testing.T) {
	cfg := &config.Config{
		RateLimitPerSecond: 2,
		BlockTimeSeconds:   10,
		TokenRateLimits:    make(map[string]config.TokenLimit),
	}

	stor := storage.NewMemoryStorage()
	rl := NewRateLimiter(stor, cfg)

	ctx := context.Background()
	clientIP := "192.168.1.1"

	// Primeira requisição - deve ser permitida
	allowed, err := rl.CheckRateLimit(ctx, clientIP, "")
	require.NoError(t, err)
	assert.True(t, allowed)

	// Segunda requisição - deve ser permitida
	allowed, err = rl.CheckRateLimit(ctx, clientIP, "")
	require.NoError(t, err)
	assert.True(t, allowed)

	// Terceira requisição - deve ser bloqueada
	allowed, err = rl.CheckRateLimit(ctx, clientIP, "")
	require.NoError(t, err)
	assert.False(t, allowed)

	// Verifica se está bloqueado
	blocked, err := stor.IsBlocked(ctx, "ip:"+clientIP)
	require.NoError(t, err)
	assert.True(t, blocked)
}

func TestRateLimiter_CheckRateLimit_Token(t *testing.T) {
	cfg := &config.Config{
		RateLimitPerSecond: 1,
		BlockTimeSeconds:   10,
		TokenRateLimits: map[string]config.TokenLimit{
			"test-token": {
				RateLimit: 3,
				BlockTime: 5,
			},
		},
	}

	stor := storage.NewMemoryStorage()
	rl := NewRateLimiter(stor, cfg)

	ctx := context.Background()
	clientIP := "192.168.1.1"
	token := "test-token"

	// Token deve ter precedência sobre IP
	// Permite 3 requisições (limite do token), não 1 (limite do IP)
	for i := 0; i < 3; i++ {
		allowed, err := rl.CheckRateLimit(ctx, clientIP, token)
		require.NoError(t, err)
		assert.True(t, allowed, "Requisição %d deveria ser permitida", i+1)
	}

	// Quarta requisição - deve ser bloqueada
	allowed, err := rl.CheckRateLimit(ctx, clientIP, token)
	require.NoError(t, err)
	assert.False(t, allowed)
}

func TestRateLimiter_Middleware(t *testing.T) {
	cfg := &config.Config{
		RateLimitPerSecond: 1,
		BlockTimeSeconds:   1,
		TokenRateLimits:    make(map[string]config.TokenLimit),
	}

	stor := storage.NewMemoryStorage()
	rl := NewRateLimiter(stor, cfg)

	// Handler de teste
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})

	middleware := rl.Middleware(handler)

	// Primeira requisição - deve ser permitida
	req := httptest.NewRequest("GET", "/test", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	rr := httptest.NewRecorder()

	middleware.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "success", rr.Body.String())

	// Segunda requisição - deve ser bloqueada
	req2 := httptest.NewRequest("GET", "/test", nil)
	req2.RemoteAddr = "192.168.1.1:12346"
	rr2 := httptest.NewRecorder()

	middleware.ServeHTTP(rr2, req2)

	assert.Equal(t, http.StatusTooManyRequests, rr2.Code)
	assert.Contains(t, rr2.Body.String(), "maximum number of requests")
}

func TestRateLimiter_Middleware_WithToken(t *testing.T) {
	cfg := &config.Config{
		RateLimitPerSecond: 1,
		BlockTimeSeconds:   10,
		TokenRateLimits: map[string]config.TokenLimit{
			"valid-token": {
				RateLimit: 2,
				BlockTime: 5,
			},
		},
	}

	stor := storage.NewMemoryStorage()
	rl := NewRateLimiter(stor, cfg)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})

	middleware := rl.Middleware(handler)

	// Primeira requisição com token - deve ser permitida
	req1 := httptest.NewRequest("GET", "/test", nil)
	req1.RemoteAddr = "192.168.1.1:12345"
	req1.Header.Set("API_KEY", "valid-token")
	rr1 := httptest.NewRecorder()

	middleware.ServeHTTP(rr1, req1)

	assert.Equal(t, http.StatusOK, rr1.Code)

	// Segunda requisição com token - deve ser permitida
	req2 := httptest.NewRequest("GET", "/test", nil)
	req2.RemoteAddr = "192.168.1.1:12346"
	req2.Header.Set("API_KEY", "valid-token")
	rr2 := httptest.NewRecorder()

	middleware.ServeHTTP(rr2, req2)

	assert.Equal(t, http.StatusOK, rr2.Code)

	// Terceira requisição com token - deve ser bloqueada
	req3 := httptest.NewRequest("GET", "/test", nil)
	req3.RemoteAddr = "192.168.1.1:12347"
	req3.Header.Set("API_KEY", "valid-token")
	rr3 := httptest.NewRecorder()

	middleware.ServeHTTP(rr3, req3)

	assert.Equal(t, http.StatusTooManyRequests, rr3.Code)
}

func TestRateLimiter_ResetAfterExpiration(t *testing.T) {
	cfg := &config.Config{
		RateLimitPerSecond: 1,
		BlockTimeSeconds:   1,
		TokenRateLimits:    make(map[string]config.TokenLimit),
	}

	stor := storage.NewMemoryStorage()
	rl := NewRateLimiter(stor, cfg)

	ctx := context.Background()
	clientIP := "192.168.1.1"

	// Primeira requisição - deve ser permitida
	allowed, err := rl.CheckRateLimit(ctx, clientIP, "")
	require.NoError(t, err)
	assert.True(t, allowed)

	// Segunda requisição - deve ser bloqueada
	allowed, err = rl.CheckRateLimit(ctx, clientIP, "")
	require.NoError(t, err)
	assert.False(t, allowed)

	// Espera expirar o bloqueio
	time.Sleep(1100 * time.Millisecond)

	// Nova requisição - deve ser permitida novamente
	allowed, err = rl.CheckRateLimit(ctx, clientIP, "")
	require.NoError(t, err)
	assert.True(t, allowed)
}
