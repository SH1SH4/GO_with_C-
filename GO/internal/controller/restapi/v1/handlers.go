package v1

import (
	"GO_with_C++/internal/controller/restapi/v1/response"
	"GO_with_C++/internal/usecase/task"
	"GO_with_C++/pkg/logger"
	"context"
	"encoding/json"
	"net/http"
)

type handler struct {
	t task.UseCase
	l logger.Interface
}

func (h *handler) helloworld(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusCreated)

	// w.Header().Set("Content-Type", "application/json")
	// json.NewEncoder(w).Encode(taskData)
}

func (h *handler) testgrpc(w http.ResponseWriter, r *http.Request) {
	resp, err := h.t.Take(context.Background())
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		h.l.Warn("BadRequest", err) // Пока лень норм писать, просто тест
		return
	}
	res := response.TestResp{
		Total: resp.Result,
		Res:   resp.Success,
	}
	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(res); err != nil {
		h.l.Warn("failed to encode response", err)
	}
}
