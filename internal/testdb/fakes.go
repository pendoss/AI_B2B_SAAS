//go:build integration

package testdb

import (
	"context"
	"sync"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/tokens"
)

// Tokens — хранилище токенов в памяти вместо vault.
type Tokens struct {
	mu    sync.Mutex
	Infos map[uuid.UUID]tokens.WBTokenInfo
	Raw   map[uuid.UUID]string
}

func NewTokens() *Tokens {
	return &Tokens{Infos: map[uuid.UUID]tokens.WBTokenInfo{}, Raw: map[uuid.UUID]string{}}
}

func (s *Tokens) Put(_ context.Context, ws uuid.UUID, info tokens.WBTokenInfo, raw string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Infos[ws], s.Raw[ws] = info, raw
	return nil
}

func (s *Tokens) Info(_ context.Context, ws uuid.UUID) (tokens.WBTokenInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i, ok := s.Infos[ws]
	if !ok {
		return tokens.WBTokenInfo{}, tokens.ErrNotFound
	}
	return i, nil
}

func (s *Tokens) Open(_ context.Context, ws uuid.UUID) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.Raw[ws]
	if !ok {
		return "", tokens.ErrNotFound
	}
	return r, nil
}
