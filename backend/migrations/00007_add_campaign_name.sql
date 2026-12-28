-- +goose Up

-- Suggested with the segment, editable by the marketer. Null until then, and for older campaigns.
ALTER TABLE campaigns ADD COLUMN name text CHECK (name ~ '\S' AND char_length(name) <= 80);
