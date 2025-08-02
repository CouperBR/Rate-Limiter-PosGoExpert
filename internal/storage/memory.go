package storage

import (
	"context"
	"sync"
	"time"
)

type MemoryStorage struct {
	mu      sync.RWMutex
	counts  map[string]counterEntry
	blocked map[string]time.Time
}

type counterEntry struct {
	count  int64
	expiry time.Time
}

func NewMemoryStorage() *MemoryStorage {
	storage := &MemoryStorage{
		counts:  make(map[string]counterEntry),
		blocked: make(map[string]time.Time),
	}

	// Inicia uma goroutine para limpar entradas expiradas
	go storage.cleanup()

	return storage
}

func (m *MemoryStorage) Increment(ctx context.Context, key string, expiration time.Duration) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	entry, exists := m.counts[key]

	if !exists || now.After(entry.expiry) {
		// Cria nova entrada ou reseta se expirou
		m.counts[key] = counterEntry{
			count:  1,
			expiry: now.Add(expiration),
		}
		return 1, nil
	}

	// Incrementa contador existente
	entry.count++
	m.counts[key] = entry
	return entry.count, nil
}

func (m *MemoryStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	blockedUntil, exists := m.blocked[key]
	if !exists {
		return false, nil
	}

	if time.Now().After(blockedUntil) {
		// Bloqueio expirou, remove da memória
		delete(m.blocked, key)
		return false, nil
	}

	return true, nil
}

func (m *MemoryStorage) Block(ctx context.Context, key string, duration time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.blocked[key] = time.Now().Add(duration)
	return nil
}

func (m *MemoryStorage) Close() error {
	// Não há conexão para fechar na implementação em memória
	return nil
}

// cleanup remove entradas expiradas periodicamente
func (m *MemoryStorage) cleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		m.mu.Lock()
		now := time.Now()

		// Limpa contadores expirados
		for key, entry := range m.counts {
			if now.After(entry.expiry) {
				delete(m.counts, key)
			}
		}

		// Limpa bloqueios expirados
		for key, blockedUntil := range m.blocked {
			if now.After(blockedUntil) {
				delete(m.blocked, key)
			}
		}

		m.mu.Unlock()
	}
}
