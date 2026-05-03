package web

import (
	"fmt"
	"net/http"
)

type Handler struct {
	RPCClient interface {
		CallEngine(string) (string, error)
	}
}

func (h *Handler) ActionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	payload := r.FormValue("data")

	result, err := h.RPCClient.CallEngine(payload)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err != nil {
		fmt.Fprintf(w, "<h2>Ошибка: %v</h2><br><a href='/'>Назад</a>", err)
		return
	}

	fmt.Fprintf(w, "<h2>Результат от C++:</h2>")
	fmt.Fprintf(w, "<p>%s</p>", result)
	fmt.Fprintf(w, "<br><a href='/'>Вернуться к управлению</a>")
}
