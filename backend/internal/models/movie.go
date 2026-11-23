package models

import (
	"slices"
	"time"

	"github.com/AyushShende25/go-movies/internal/validator"
)

type Movie struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	ReleaseDate time.Time `json:"release_date"`
	RunTime     int       `json:"runtime"`
	MPAARating  string    `json:"mpaa_rating"`
	Description string    `json:"description"`
	Image       string    `json:"image"`
	CreatedAt   time.Time `json:"-"`
}

type MovieInput struct {
	Title       string    `json:"title"`
	ReleaseDate time.Time `json:"release_date"`
	RunTime     int       `json:"runtime"`
	MPAARating  string    `json:"mpaa_rating"`
	Description string    `json:"description"`
	Image       string    `json:"image"`
}

var validRatings = []string{"G", "PG", "PG-13", "R", "NC-17"}

func ValidateMovie(v *validator.Validator, movie *MovieInput) {
	v.Check(movie.Title != "", "title", "must be provided")
	v.Check(len(movie.Title) <= 500, "title", "must not be more than 500 bytes long")

	v.Check(!movie.ReleaseDate.IsZero(), "release_date", "must be provided")
	v.Check(!movie.ReleaseDate.After(time.Now()), "release_date", "must not be in the future")

	v.Check(movie.RunTime > 0, "runtime", "must be a positive integer")
	v.Check(slices.Contains(validRatings, movie.MPAARating), "mpaa_rating", "must be a valid MPAA rating")
	v.Check(len(movie.Description) <= 5000, "description", "must not be more than 5000 bytes long")
}
