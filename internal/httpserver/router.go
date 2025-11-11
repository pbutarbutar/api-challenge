package httpserver

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/pbutarbutar/api-challenge/internal/handlers"
)

func Router(h handlers.ReportHandler) http.Handler {
	r := chi.NewRouter()

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/students/{id}/report", h.GetStudentReport)
	})

	return r
}
