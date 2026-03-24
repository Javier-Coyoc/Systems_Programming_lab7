package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"time"
)

// GET /students
func (app *application) listStudents(w http.ResponseWriter, r *http.Request) {
	query := `
		SELECT id, name, programme, year, created_at
		FROM students
		ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var students []Student

	for rows.Next() {
		var s Student
		err := rows.Scan(&s.ID, &s.Name, &s.Programme, &s.Year, &s.CreatedAt)
		if err != nil {
			app.serverError(w, err)
			return
		}
		students = append(students, s)
	}

	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	if students == nil {
		students = []Student{}
	}

	app.writeJSON(w, http.StatusOK, envelope{"students": students}, nil)
}

// GET /students/{id}
func (app *application) getStudent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	query := `
		SELECT id, name, programme, year, created_at
		FROM students
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var s Student
	err = app.db.QueryRowContext(ctx, query, id).Scan(
		&s.ID, &s.Name, &s.Programme, &s.Year, &s.CreatedAt,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			app.notFound(w)
		default:
			app.serverError(w, err)
		}
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"student": s}, nil)
}

// POST /students
func (app *application) createStudent(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name      string `json:"name"`
		Programme string `json:"programme"`
		Year      int    `json:"year"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequest(w, err.Error())
		return
	}

	v := newValidator()
	v.Check(input.Name != "", "name", "must be provided")
	v.Check(len(input.Name) <= 100, "name", "must not exceed 100 characters")
	v.Check(input.Programme != "", "programme", "must be provided")
	v.Check(between(input.Year, 1, 4), "year", "must be between 1 and 4")

	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	query := `
		INSERT INTO students (name, programme, year)
		VALUES ($1, $2, $3)
		RETURNING id, created_at`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var s Student
	s.Name = input.Name
	s.Programme = input.Programme
	s.Year = input.Year

	err = app.db.QueryRowContext(ctx, query,
		input.Name, input.Programme, input.Year,
	).Scan(&s.ID, &s.CreatedAt)
	if err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusCreated, envelope{"student": s}, nil)
}

// PUT /students/{id}
func (app *application) updateStudent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	var input struct {
		Name      string `json:"name"`
		Programme string `json:"programme"`
		Year      int    `json:"year"`
	}

	err = app.readJSON(w, r, &input)
	if err != nil {
		app.badRequest(w, err.Error())
		return
	}

	v := newValidator()
	v.Check(input.Name != "", "name", "must be provided")
	v.Check(len(input.Name) <= 100, "name", "must not exceed 100 characters")
	v.Check(input.Programme != "", "programme", "must be provided")
	v.Check(between(input.Year, 1, 4), "year", "must be between 1 and 4")

	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	query := `
		UPDATE students
		SET name = $1, programme = $2, year = $3
		WHERE id = $4`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	result, err := app.db.ExecContext(ctx, query,
		input.Name, input.Programme, input.Year, id,
	)
	if err != nil {
		app.serverError(w, err)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		app.serverError(w, err)
		return
	}
	if rowsAffected == 0 {
		app.notFound(w)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"student": Student{
		ID: id, Name: input.Name, Programme: input.Programme, Year: input.Year,
	}}, nil)
}

// DELETE /students/{id}
func (app *application) deleteStudent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	query := `DELETE FROM students WHERE id = $1`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	result, err := app.db.ExecContext(ctx, query, id)
	if err != nil {
		app.serverError(w, err)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		app.serverError(w, err)
		return
	}
	if rowsAffected == 0 {
		app.notFound(w)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
