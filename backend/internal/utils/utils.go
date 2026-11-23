package utils

import (
	"net/http"
	"slices"
)

type Middlewares func(http.Handler) http.Handler

func ApplyMiddlewares(handler http.Handler, mws ...Middlewares) http.Handler {
	for _, mw := range slices.Backward(mws) {
		handler = mw(handler)
	}
	return handler
}
