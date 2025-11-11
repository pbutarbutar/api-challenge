package handlers

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/pbutarbutar/api-challenge/internal/backend"
	"github.com/pbutarbutar/api-challenge/internal/pdf"
)

type ReportHandler struct {
	client *backend.Client
}

func NewReportHandler(c *backend.Client) ReportHandler { return ReportHandler{client: c} }

func (h ReportHandler) GetStudentReport(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, "missing student id", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()

	student, err := h.client.GetStudentByID(ctx, id)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to fetch student: %v", err), http.StatusBadGateway)
		return
	}

	bytes, err := pdf.BuildStudentReport(student)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to build pdf: %v", err), http.StatusInternalServerError)
		return
	}

	filename := fmt.Sprintf("student_%s_report.pdf", id)
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filename+"\"")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(bytes)
}
