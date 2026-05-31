package handlers

import (
	"net/http"
	"strconv"
)

func parseIntFromQuery(w http.ResponseWriter, r *http.Request, name string) (int, bool) {
	rawValue := r.URL.Query().Get(name)
	if rawValue == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": name + " is required",
		})
		return 0, false
	}

	value, err := strconv.Atoi(rawValue)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": name + " must be an integer",
		})
		return 0, false
	}

	return value, true
}
