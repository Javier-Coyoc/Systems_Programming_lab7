-- Migration 002 DOWN: drop courses table

DROP INDEX IF EXISTS idx_courses_title;
DROP INDEX IF EXISTS idx_courses_code;
DROP TABLE IF EXISTS courses;
