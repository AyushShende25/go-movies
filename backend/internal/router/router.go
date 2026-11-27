package router

import (
	"net/http"

	"github.com/AyushShende25/go-movies/internal/handlers"
)

type Dependencies struct {
	MovieHandler *handlers.MovieHandler
}

func New(deps Dependencies) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /v1/movies", deps.MovieHandler.GetAll)
	mux.HandleFunc("POST /v1/movies", deps.MovieHandler.Save)
	mux.HandleFunc("GET /v1/movies/{id}", deps.MovieHandler.Get)
	mux.HandleFunc("PATCH /v1/movies/{id}", deps.MovieHandler.Update)
	mux.HandleFunc("DELETE /v1/movies/{id}", deps.MovieHandler.Delete)

	return mux
}
