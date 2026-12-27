-- +goose Up

-- Validated LLM answers. The key is a hash of the whole request, so a new prompt, schema or model never finds an old answer.
CREATE TABLE llm_responses (
    key        text        PRIMARY KEY,
    answer     jsonb       NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
