package handler

import (
	"encoding/json"
	"net/http"

	"github.com/rtsarkov/weather-subscribe/internal/subscribe/dto"
)

func (h *Handler) Subscribe() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		input := &dto.Input{}

		if err := json.NewDecoder(r.Body).Decode(input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := h.service.Add(input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}
}
