package postgres

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/testdatabase"
)

func TestAnswersAreReplacedAndExpire(t *testing.T) {
	pool, err := pgxpool.New(t.Context(), testdatabase.Create(t))
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	defer pool.Close()
	if _, err := Migrate(t.Context(), pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	store := NewAnswerStore(pool, time.Hour)
	save := func(answerKey, answer string) {
		t.Helper()
		if err := store.SaveAnswer(t.Context(), answerKey, []byte(answer)); err != nil {
			t.Fatalf("SaveAnswer: %v", err)
		}
	}
	expect := func(answerKey, expected string) {
		t.Helper()
		if answer, err := store.FindAnswer(t.Context(), answerKey); err != nil || string(answer) != expected {
			t.Errorf("FindAnswer(%s) = %q, %v, want %q", answerKey, answer, err, expected)
		}
	}

	expect("a", "")
	save("a", `{"text": "ilk"}`)
	save("a", `{"text": "yeni"}`)
	expect("a", `{"text": "yeni"}`)

	if _, err := pool.Exec(t.Context(), "UPDATE llm_responses SET created_at = now() - interval '61 minutes'"); err != nil {
		t.Fatalf("age the answer: %v", err)
	}
	expect("a", "")
	save("b", `{}`)
	var storedCount int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM llm_responses").Scan(&storedCount); err != nil || storedCount != 1 {
		t.Errorf("stored answers = %d, %v, want only the new one", storedCount, err)
	}
}
