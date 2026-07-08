package httputil

import (
	"encoding/json"
	"log"
	"net/http"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func RespondError(w http.ResponseWriter, status int, message string) {
	if status >= 500 {
		log.Printf("server error: %s", message)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}

func RespondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func BadRequest(w http.ResponseWriter, msg string)      { RespondError(w, http.StatusBadRequest, msg) }
func Unauthorized(w http.ResponseWriter, msg string)     { RespondError(w, http.StatusUnauthorized, msg) }
func Forbidden(w http.ResponseWriter, msg string)        { RespondError(w, http.StatusForbidden, msg) }
func NotFound(w http.ResponseWriter, msg string)         { RespondError(w, http.StatusNotFound, msg) }
func MethodNotAllowed(w http.ResponseWriter, msg string) { RespondError(w, http.StatusMethodNotAllowed, msg) }
func InternalError(w http.ResponseWriter, msg string)    { RespondError(w, http.StatusInternalServerError, msg) }
func Conflict(w http.ResponseWriter, msg string)         { RespondError(w, http.StatusConflict, msg) }
