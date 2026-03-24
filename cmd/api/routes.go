package main

import "net/http"

func (app *application) routes() *http.ServeMux {
	mux := http.NewServeMux()

	// Student routes
	mux.HandleFunc("GET /students", app.listStudents)
	mux.HandleFunc("GET /students/{id}", app.getStudent)
	mux.HandleFunc("POST /students", app.createStudent)
	mux.HandleFunc("PUT /students/{id}", app.updateStudent)
	mux.HandleFunc("DELETE /students/{id}", app.deleteStudent)

	// Course routes
	mux.HandleFunc("GET /courses", app.listCourses)
	mux.HandleFunc("POST /courses", app.createCourse)
	mux.HandleFunc("GET /courses/{id}", app.getCourse)
	mux.HandleFunc("PUT /courses/{id}", app.updateCourse)
	mux.HandleFunc("DELETE /courses/{id}", app.deleteCourse)

	// Health check
	mux.HandleFunc("GET /health", app.health)

	return mux
}
