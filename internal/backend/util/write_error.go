package util

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/xueaaaa/mikata-vpn/internal/backend/errors"
)

func WriteError(w http.ResponseWriter, statusCode int, msg string) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	jsonErr := errors.ErrorResponse{
		Message:   msg,
		Timestamp: time.Now().UTC(),
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "    ")
	encoder.Encode(jsonErr)
}
