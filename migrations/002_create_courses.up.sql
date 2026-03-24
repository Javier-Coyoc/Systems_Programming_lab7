-- Migration 002 UP: courses table

CREATE TABLE IF NOT EXISTS courses (
    id          BIGSERIAL    PRIMARY KEY,
    code        VARCHAR(10)  NOT NULL UNIQUE,
    title       VARCHAR(150) NOT NULL,
    description TEXT         NOT NULL DEFAULT '',
    credits     SMALLINT     NOT NULL CHECK (credits BETWEEN 1 AND 6),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_courses_code  ON courses (code);
CREATE INDEX IF NOT EXISTS idx_courses_title ON courses (title);

INSERT INTO courses (code, title, description, credits) VALUES
    ('CS101', 'Introduction to Programming',  'Fundamentals of programming using Python.', 3),
    ('CS201', 'Data Structures & Algorithms', 'Arrays, linked lists, trees, sorting.',     3),
    ('CS301', 'Database Systems',             'Relational model, SQL, transactions.',       3),
    ('CS401', 'Software Engineering',         'Agile methods, design patterns, testing.',   3)
ON CONFLICT DO NOTHING;

