package v1

import (
	"GO_with_C++/internal/usecase/task"
	"GO_with_C++/pkg/logger"
	"net/http"
	"os"
)

// NewRoutes -.
func NewRouter(mux *http.ServeMux, t task.UseCase, l logger.Interface) {
	h := &handler{
		t: t,
		l: l,
	}

	// 1. Указываем путь к корню статики
	staticFS := os.DirFS("/app/internal/web/static")

	// 2. FileServer автоматически берет путь из URL, отрезает префикс и ищет в FS
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(staticFS)))
	mux.HandleFunc("GET /index", h.helloworld)
	mux.HandleFunc("GET /status", h.checkStatus)

}
