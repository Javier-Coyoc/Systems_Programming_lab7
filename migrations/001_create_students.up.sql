-- Migration 001 UP: students table

CREATE TABLE IF NOT EXISTS students (
    id          BIGSERIAL    PRIMARY KEY,
    name        VARCHAR(100) NOT NULL,
    programme   TEXT         NOT NULL,
    year        SMALLINT     NOT NULL CHECK (year BETWEEN 1 AND 4),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_students_name ON students (name);

INSERT INTO students (name, programme, year) VALUES
    ('Eve Castillo',  'BSc Computer Science',    2),
    ('Marco Tillett', 'BSc Computer Science',    3),
    ('Aisha Gentle',  'BSc Information Systems', 1),
    ('Raj Palacio',   'BSc Computer Science',    4)
ON CONFLICT DO NOTHING;
