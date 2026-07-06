package v1

import (
	"GO_with_C++/internal/usecase/task"
	"GO_with_C++/pkg/logger"
	"net/http"
)

// NewRoutes -.
func NewRouter(mux *http.ServeMux, t task.UseCase, l logger.Interface) {
	h := &handler{
		t: t,
		l: l,
	}

	mux.HandleFunc("GET /", h.helloworld)
	mux.HandleFunc("GET /test", h.testgrpc)
}
