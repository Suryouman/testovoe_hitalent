package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/Suryouman/testovoe_hitalent/internal/service"
)

const maxBodyBytes = 1 << 20 // 1 MiB

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// handleServiceError maps service.AppError to HTTP responses.
// Unexpected errors are logged internally and returned as 500 to avoid leaking details.
func handleServiceError(w http.ResponseWriter, err error) {
	var ae *service.AppError
	if errors.As(err, &ae) {
		writeError(w, ae.Status, ae.Message)
		return
	}
	log.Printf("internal error: %v", err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}

func validateField(value string) (string, bool) {
	v := strings.TrimSpace(value)
	if v == "" || len([]rune(v)) > 200 {
		return "", false
	}
	return v, true
}

func pathID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}
