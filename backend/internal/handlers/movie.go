package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/AyushShende25/go-movies/internal/httpx"
	"github.com/AyushShende25/go-movies/internal/models"
	"github.com/AyushShende25/go-movies/internal/repositories"
	"github.com/AyushShende25/go-movies/internal/validator"
)

type MovieStore interface {
	GetAll(context.Context) ([]models.Movie, error)
	Insert(context.Context, *models.MovieInput) (*models.Movie, error)
	Get(context.Context, int) (*models.Movie, error)
	Update(context.Context, *models.Movie) error
	Delete(context.Context, int) error
}

type MovieHandler struct {
	repo MovieStore
	eh   httpx.ErrorHandler
}

func NewMovieHandler(repo MovieStore, eh httpx.ErrorHandler) *MovieHandler {
	return &MovieHandler{
		repo: repo,
		eh:   eh,
	}
}

func (h *MovieHandler) parseID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		return 0, errors.New("invalid id parameter")
	}
	return id, nil
}

func (h *MovieHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	movies, err := h.repo.GetAll(r.Context())
	if err != nil {
		h.eh.ServerErrorResponse(w, r, err)
		return
	}

	if err := httpx.WriteJSON(w, http.StatusOK, httpx.Envelope{"movies": movies}, nil); err != nil {
		h.eh.ServerErrorResponse(w, r, err)
	}
}

func (h *MovieHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseID(r)
	if err != nil {
		h.eh.NotFoundErrorResponse(w, r)
		return
	}

	m, err := h.repo.Get(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrRecordNotFound):
			h.eh.NotFoundErrorResponse(w, r)
		default:
			h.eh.ServerErrorResponse(w, r, err)
		}
		return
	}

	if err := httpx.WriteJSON(w, http.StatusOK, httpx.Envelope{"movie": m}, nil); err != nil {
		h.eh.ServerErrorResponse(w, r, err)
	}
}

func (h *MovieHandler) Save(w http.ResponseWriter, r *http.Request) {
	var input models.MovieInput

	if err := httpx.ReadJSON(w, r, &input); err != nil {
		h.eh.BadRequestErrorResponse(w, r, err)
		return
	}

	v := validator.New()
	if models.ValidateMovie(v, &input); !v.Valid() {
		h.eh.FailedValidationErrorResponse(w, r, v.Errors)
		return
	}

	m, err := h.repo.Insert(r.Context(), &input)
	if err != nil {
		h.eh.ServerErrorResponse(w, r, err)
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/movies/%d", m.ID))

	if err := httpx.WriteJSON(w, http.StatusCreated, httpx.Envelope{"movie": m}, headers); err != nil {
		h.eh.ServerErrorResponse(w, r, err)
	}
}

func (h *MovieHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseID(r)
	if err != nil {
		h.eh.NotFoundErrorResponse(w, r)
		return
	}

	movie, err := h.repo.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, repositories.ErrRecordNotFound) {
			h.eh.NotFoundErrorResponse(w, r)
		} else {
			h.eh.ServerErrorResponse(w, r, err)
		}
		return
	}

	var input models.PatchMovieInput
	if err := httpx.ReadJSON(w, r, &input); err != nil {
		h.eh.BadRequestErrorResponse(w, r, err)
		return
	}

	v := validator.New()
	if models.ValidatePatchMovie(v, &input); !v.Valid() {
		h.eh.FailedValidationErrorResponse(w, r, v.Errors)
		return
	}

	if input.Title != nil {
		movie.Title = *input.Title
	}
	if input.ReleaseDate != nil {
		movie.ReleaseDate = *input.ReleaseDate
	}
	if input.RunTime != nil {
		movie.RunTime = *input.RunTime
	}
	if input.MPAARating != nil {
		movie.MPAARating = *input.MPAARating
	}
	if input.Description != nil {
		movie.Description = *input.Description
	}
	if input.Image != nil {
		movie.Image = *input.Image
	}

	err = h.repo.Update(r.Context(), movie)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrEditConflict):
			h.eh.EditConflictErrorResponse(w, r)
		default:
			h.eh.ServerErrorResponse(w, r, err)
		}
		return
	}

	if err := httpx.WriteJSON(w, http.StatusOK, httpx.Envelope{"movie": movie}, nil); err != nil {
		h.eh.ServerErrorResponse(w, r, err)
	}
}

func (h *MovieHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseID(r)
	if err != nil {
		h.eh.NotFoundErrorResponse(w, r)
		return
	}

	err = h.repo.Delete(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrRecordNotFound):
			h.eh.NotFoundErrorResponse(w, r)
		default:
			h.eh.ServerErrorResponse(w, r, err)
		}
		return
	}

	if err := httpx.WriteJSON(w, http.StatusOK, httpx.Envelope{"message": "movie successfully deleted"}, nil); err != nil {
		h.eh.ServerErrorResponse(w, r, err)
	}
}
