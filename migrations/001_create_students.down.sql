-- Migration 001 DOWN: drop students table

DROP INDEX  IF EXISTS idx_students_name;
DROP TABLE  IF EXISTS students;
