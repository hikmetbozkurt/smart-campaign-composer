package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AnswerStore keeps LLM answers until their lifetime is over.
type AnswerStore struct {
	pool     *pgxpool.Pool
	lifetime time.Duration
}

// NewAnswerStore creates an AnswerStore.
func NewAnswerStore(pool *pgxpool.Pool, lifetime time.Duration) *AnswerStore {
	return &AnswerStore{pool: pool, lifetime: lifetime}
}

// FindAnswer implements composer.AnswerStore.
func (s *AnswerStore) FindAnswer(ctx context.Context, answerKey string) ([]byte, error) {
	var answer []byte
	err := s.pool.QueryRow(ctx, "SELECT answer FROM llm_responses WHERE key = $1 AND created_at > now() - $2::interval",
		answerKey, s.lifetime).Scan(&answer)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("find llm answer: %w", err)
	}
	return answer, nil
}

// SaveAnswer implements composer.AnswerStore. It also removes the answers that are too old.
func (s *AnswerStore) SaveAnswer(ctx context.Context, answerKey string, answer []byte) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO llm_responses (key, answer) VALUES ($1, $2)
		ON CONFLICT (key) DO UPDATE SET answer = excluded.answer, created_at = excluded.created_at`, answerKey, answer)
	if err != nil {
		return fmt.Errorf("save llm answer: %w", err)
	}
	if _, err := s.pool.Exec(ctx, "DELETE FROM llm_responses WHERE created_at <= now() - $1::interval", s.lifetime); err != nil {
		return fmt.Errorf("remove old llm answers: %w", err)
	}
	return nil
}
