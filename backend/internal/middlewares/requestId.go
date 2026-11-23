package middlewares

import (
	"net/http"
	"uuid"

	"github.com/AyushShende25/go-movies/internal/utils"
)

const requestId = "X-Request-ID"

func (m *Middleware) RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		id := r.Header.Get(requestId)
		if id == "" {
			id = uuid.NewV4().String()
		}

		w.Header().Set(requestId, id)

		ctx := utils.WithRequestID(r.Context(), id)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
