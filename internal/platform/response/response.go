package response

import (
	"encoding/json"
	"net/http"
)

const (
	CodeDatabaseError           = "database_error"
	CodeInvalidJSON             = "invalid_json"
	CodeMissingToken            = "missing_token"
	CodeRepositoryNotConfigured = "repository_not_configured"
)

func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func Error(w http.ResponseWriter, status int, code, message string) {
	JSON(w, status, map[string]string{
		"code":    code,
		"message": message,
	})
}
