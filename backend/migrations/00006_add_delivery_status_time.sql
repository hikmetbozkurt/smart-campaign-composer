-- +goose Up

-- When a delivery reached its status. A list of one status is sorted by it: whoever arrives during
-- the sending comes last, so no page that was already read misses a row.
ALTER TABLE deliveries ADD COLUMN status_changed_at timestamptz NOT NULL DEFAULT now();

-- A trigger, so that no statement that changes a status can forget it.
-- +goose StatementBegin
CREATE FUNCTION set_status_changed_at() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.status_changed_at := clock_timestamp();
    RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER deliveries_status_changed BEFORE UPDATE OF status ON deliveries
    FOR EACH ROW WHEN (OLD.status IS DISTINCT FROM NEW.status)
    EXECUTE FUNCTION set_status_changed_at();
