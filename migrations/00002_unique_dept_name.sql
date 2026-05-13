-- +goose UP
CREATE UNIQUE INDEX uq_departments_name_parent
    ON departments (name, COALESCE(parent_id, 0));

-- +goose DOWN
DROP INDEX IF EXISTS uq_departments_name_parent;
