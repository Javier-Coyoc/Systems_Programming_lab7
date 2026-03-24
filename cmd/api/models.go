package main

import "time"

// Student represents a row in the students table.
type Student struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Programme string    `json:"programme"`
	Year      int       `json:"year"`
	CreatedAt time.Time `json:"created_at"`
}

// Course represents a row in the courses table.
type Course struct {
	ID          int64     `json:"id"`
	Code        string    `json:"code"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Credits     int       `json:"credits"`
	CreatedAt   time.Time `json:"created_at"`
}
