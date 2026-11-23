package repositories

import (
	"context"
	"database/sql"
	"errors"

	"github.com/AyushShende25/go-movies/internal/models"
)

type MovieRepository struct {
	db *sql.DB
}

var (
	ErrRecordNotFound = errors.New("record not found")
)

func NewMovieRepository(db *sql.DB) *MovieRepository {
	return &MovieRepository{
		db: db,
	}
}

func (r *MovieRepository) GetAll(ctx context.Context) ([]models.Movie, error) {
	query := `
		SELECT id, title, release_date, runtime, mpaa_rating, description, image, created_at 
		FROM movies
		ORDER BY id DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	movies := make([]models.Movie, 0)

	for rows.Next() {
		var movie models.Movie

		err := rows.Scan(
			&movie.ID,
			&movie.Title,
			&movie.ReleaseDate,
			&movie.RunTime,
			&movie.MPAARating,
			&movie.Description,
			&movie.Image,
			&movie.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		movies = append(movies, movie)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return movies, nil
}

func (r *MovieRepository) Get(ctx context.Context, id int) (*models.Movie, error) {
	if id < 1 {
		return nil, ErrRecordNotFound
	}

	query := `
	SELECT id, title, release_date, runtime, mpaa_rating, description, image, created_at
	FROM movies
	WHERE id = $1`

	var movie models.Movie
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&movie.ID,
		&movie.Title,
		&movie.ReleaseDate,
		&movie.RunTime,
		&movie.MPAARating,
		&movie.Description,
		&movie.Image,
		&movie.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &movie, err
}

func (r *MovieRepository) Insert(ctx context.Context, input *models.MovieInput) (*models.Movie, error) {

	query := `
	INSERT INTO movies (title, release_date, runtime, mpaa_rating, description, image)
	VALUES ($1, $2, $3, $4, $5, $6)
	RETURNING id, title, release_date, runtime, mpaa_rating, description, image, created_at`

	args := []any{
		input.Title,
		input.ReleaseDate,
		input.RunTime,
		input.MPAARating,
		input.Description,
		input.Image,
	}

	var movie models.Movie
	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&movie.ID,
		&movie.Title,
		&movie.ReleaseDate,
		&movie.RunTime,
		&movie.MPAARating,
		&movie.Description,
		&movie.Image,
		&movie.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &movie, nil
}

func (r *MovieRepository) Update(ctx context.Context, input *models.MovieInput, id int) (*models.Movie, error) {
	if id < 1 {
		return nil, ErrRecordNotFound
	}

	query := `
	UPDATE movies
	SET title = $1, release_date = $2, runtime = $3, mpaa_rating = $4, description = $5, image = $6
	WHERE id = $7
	RETURNING id, title, release_date, runtime, mpaa_rating, description, image, created_at`

	args := []any{
		input.Title,
		input.ReleaseDate,
		input.RunTime,
		input.MPAARating,
		input.Description,
		input.Image,
		id,
	}

	var movie models.Movie
	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&movie.ID,
		&movie.Title,
		&movie.ReleaseDate,
		&movie.RunTime,
		&movie.MPAARating,
		&movie.Description,
		&movie.Image,
		&movie.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &movie, nil
}

func (r *MovieRepository) Delete(ctx context.Context, id int) error {
	if id < 1 {
		return ErrRecordNotFound
	}

	query := `DELETE FROM movies WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrRecordNotFound
	}

	return nil
}
