package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx"
	"github.com/rtsarkov/go-wether-service/internal/city"
)

func (h *Handler) GetCityWeather(w http.ResponseWriter, r *http.Request) {
	cityName := chi.URLParam(r, "city")

	fmt.Printf("Requested city: %s\n", cityName)

	weather, err := h.service.GetCityWeather(cityName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("not found"))
			return
		}
		if errors.Is(err, city.ErrCityNotFound) {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("city not found"))
			return
		}

		w.WriteHeader(http.StatusInternalServerError)
		slog.Error("Error getting city weather", slog.String("error", err.Error()))
		w.Write([]byte("internal error"))
		return
	}

	var raw []byte
	raw, err = json.Marshal(weather)
	if err != nil {
		log.Println(err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("internal error"))
		return
	}

	_, err = w.Write(raw)
	if err != nil {
		log.Println(err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("internal error"))
		return
	}
}
