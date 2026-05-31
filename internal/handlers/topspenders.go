package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/frankyung/top-spenders/internal/topspenders"
)

type TopSpendersHandler struct {
	topSenderService *topspenders.Service
}

func NewTopSpendersHandler(topSenderService *topspenders.Service) *TopSpendersHandler {
	return &TopSpendersHandler{
		topSenderService: topSenderService,
	}
}

func (ts *TopSpendersHandler) GetTopSpenders(w http.ResponseWriter, r *http.Request) {
	year, ok := parseIntFromQuery(w, r, "year")
	if !ok {
		return
	}

	month, ok := parseIntFromQuery(w, r, "month")
	if !ok {
		return
	}
	if month < 1 || month > 12 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "month must be between 1 and 12",
		})
		return
	}

	limit := 5
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		parsedLimit, err := strconv.Atoi(rawLimit)
		if err != nil || parsedLimit <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "limit must be a positive integer",
			})
			return
		}
		limit = parsedLimit
	}

	requestedMonth := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	spenders, err := ts.topSenderService.GetTopSpenders(r.Context(), requestedMonth, limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"year":        year,
		"month":       month,
		"topSpenders": spenders,
	})
}
