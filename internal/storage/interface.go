package storage

import (
	"context"
	"time"
)

// Storage define a interface para diferentes mecanismos de persistência
type Storage interface {
	// Increment incrementa o contador para uma chave e retorna o valor atual
	Increment(ctx context.Context, key string, expiration time.Duration) (int64, error)

	// IsBlocked verifica se uma chave está bloqueada
	IsBlocked(ctx context.Context, key string) (bool, error)

	// Block bloqueia uma chave por um determinado tempo
	Block(ctx context.Context, key string, duration time.Duration) error

	// Close fecha a conexão com o storage
	Close() error
}
