package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"time"
)

// GET /courses
func (app *application) listCourses(w http.ResponseWriter, r *http.Request) {
	query := `
		SELECT id, code, title, description, credits, created_at
		FROM courses
		ORDER BY code`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var courses []Course

	for rows.Next() {
		var c Course
		err := rows.Scan(&c.ID, &c.Code, &c.Title, &c.Description, &c.Credits, &c.CreatedAt)
		if err != nil {
			app.serverError(w, err)
			return
		}
		courses = append(courses, c)
	}

	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	if courses == nil {
		courses = []Course{}
	}

	app.writeJSON(w, http.StatusOK, envelope{"courses": courses}, nil)
}

// GET /courses/{id}
func (app *application) getCourse(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	query := `
		SELECT id, code, title, description, credits, created_at
		FROM courses
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var c Course
	err = app.db.QueryRowContext(ctx, query, id).Scan(
		&c.ID, &c.Code, &c.Title, &c.Description, &c.Credits, &c.CreatedAt,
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

	app.writeJSON(w, http.StatusOK, envelope{"course": c}, nil)
}

// POST /courses
func (app *application) createCourse(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Code        string `json:"code"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Credits     int    `json:"credits"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequest(w, err.Error())
		return
	}

	v := newValidator()
	v.Check(input.Code != "", "code", "must be provided")
	v.Check(input.Title != "", "title", "must be provided")
	v.Check(between(input.Credits, 1, 6), "credits", "must be between 1 and 6")

	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	query := `
		INSERT INTO courses (code, title, description, credits)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var c Course
	c.Code = input.Code
	c.Title = input.Title
	c.Description = input.Description
	c.Credits = input.Credits

	err = app.db.QueryRowContext(ctx, query,
		input.Code, input.Title, input.Description, input.Credits,
	).Scan(&c.ID, &c.CreatedAt)
	if err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusCreated, envelope{"course": c}, nil)
}

// PUT /courses/{id}
func (app *application) updateCourse(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	var input struct {
		Code        string `json:"code"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Credits     int    `json:"credits"`
	}

	err = app.readJSON(w, r, &input)
	if err != nil {
		app.badRequest(w, err.Error())
		return
	}

	v := newValidator()
	v.Check(input.Code != "", "code", "must be provided")
	v.Check(input.Title != "", "title", "must be provided")
	v.Check(between(input.Credits, 1, 6), "credits", "must be between 1 and 6")

	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	query := `
		UPDATE courses
		SET code = $1, title = $2, description = $3, credits = $4
		WHERE id = $5`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	result, err := app.db.ExecContext(ctx, query,
		input.Code, input.Title, input.Description, input.Credits, id,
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

	app.writeJSON(w, http.StatusOK, envelope{"course": Course{
		ID: id, Code: input.Code, Title: input.Title,
		Description: input.Description, Credits: input.Credits,
	}}, nil)
}

// DELETE /courses/{id}
func (app *application) deleteCourse(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	query := `DELETE FROM courses WHERE id = $1`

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
