package mockprovider

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errKeyReused = errors.New("idempotency key belongs to a different message")

// MessageStore keeps the accepted messages in the mock_provider schema.
type MessageStore struct {
	pool *pgxpool.Pool
}

// NewMessageStore creates a MessageStore.
func NewMessageStore(pool *pgxpool.Pool) *MessageStore {
	return &MessageStore{pool: pool}
}

// accept saves the message once and returns its provider message id. The same key and message return the first id.
func (s *MessageStore) accept(ctx context.Context, idempotencyKey string, message Message) (string, error) {
	var providerMessageID string
	err := s.pool.QueryRow(ctx, `
		INSERT INTO mock_provider.messages (idempotency_key, channel, recipient_address, subject, body)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (idempotency_key) DO NOTHING
		RETURNING provider_message_id::text`,
		idempotencyKey, message.Channel, message.To, message.Subject, message.Body).Scan(&providerMessageID)
	if err == nil {
		return providerMessageID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("save message: %w", err)
	}
	var isSameMessage bool
	err = s.pool.QueryRow(ctx, `
		SELECT provider_message_id::text,
		       (channel, recipient_address, body) = ($2, $3, $5) AND subject IS NOT DISTINCT FROM $4
		FROM mock_provider.messages WHERE idempotency_key = $1`,
		idempotencyKey, message.Channel, message.To, message.Subject, message.Body).Scan(&providerMessageID, &isSameMessage)
	if err != nil {
		return "", fmt.Errorf("find first message: %w", err)
	}
	if !isSameMessage {
		return "", errKeyReused
	}
	return providerMessageID, nil
}

// hasKey tells whether a message with this key was accepted before.
func (s *MessageStore) hasKey(ctx context.Context, idempotencyKey string) (bool, error) {
	var isFound bool
	err := s.pool.QueryRow(ctx, "SELECT EXISTS (SELECT FROM mock_provider.messages WHERE idempotency_key = $1)",
		idempotencyKey).Scan(&isFound)
	if err != nil {
		return false, fmt.Errorf("find idempotency key: %w", err)
	}
	return isFound, nil
}

// list returns the accepted messages, oldest first.
func (s *MessageStore) list(ctx context.Context) ([]AcceptedMessage, error) {
	rows, _ := s.pool.Query(ctx, `
		SELECT idempotency_key, provider_message_id::text, channel, recipient_address, subject, body, accepted_at
		FROM mock_provider.messages ORDER BY accepted_at, provider_message_id`)
	messages, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (AcceptedMessage, error) {
		var message AcceptedMessage
		err := row.Scan(&message.IdempotencyKey, &message.ProviderMessageID, &message.Channel, &message.To,
			&message.Subject, &message.Body, &message.AcceptedAt)
		return message, err
	})
	if err != nil {
		return nil, fmt.Errorf("list messages: %w", err)
	}
	return messages, nil
}
