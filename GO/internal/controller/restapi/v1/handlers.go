package v1

import (
	"GO_with_C++/internal/controller/restapi/v1/response"
	"GO_with_C++/internal/usecase/task"
	"GO_with_C++/pkg/logger"
	"context"
	"encoding/json"
	"html/template"
	"net/http"
)

type handler struct {
	t task.UseCase
	l logger.Interface
}

func (h *handler) helloworld(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles(
		"internal/web/templates/navbar.html",
		"internal/web/templates/index.html",
	)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	tmpl.ExecuteTemplate(w, "navbar.html", nil)
}

func (h *handler) checkStatus(w http.ResponseWriter, r *http.Request) {
	resp, err := h.t.Take(context.Background())
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		h.l.Warn("BadRequest", err) // Пока лень норм писать, просто тест
		return
	}
	res := response.StatusResp{
		Message: resp.Message,
	}
	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(res); err != nil {
		h.l.Warn("failed to encode response", err)
	}
}
