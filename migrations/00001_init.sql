-- +goose Up
CREATE TABLE IF NOT EXISTS departments (
  id          BIGSERIAL PRIMARY KEY,
  name        VARCHAR(200) NOT NULL,
  parent_id   BIGINT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT fk_departments_parent
    FOREIGN KEY (parent_id) REFERENCES departments(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_departments_parent_name
ON departments (COALESCE(parent_id, 0), name);

CREATE TABLE IF NOT EXISTS employees (
  id             BIGSERIAL PRIMARY KEY,
  department_id  BIGINT NOT NULL,
  full_name      VARCHAR(200) NOT NULL,
  position       VARCHAR(200) NOT NULL,
  hired_at       DATE NULL,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT fk_employees_department
    FOREIGN KEY (department_id) REFERENCES departments(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS ix_employees_department_id ON employees(department_id);

-- +goose Down
DROP TABLE IF EXISTS employees;
DROP TABLE IF EXISTS departments;
