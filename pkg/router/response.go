package router

import (
	"encoding/json"
	"net/http"
)

// ResponseHelper provides router-agnostic response utilities
type ResponseHelper struct{}

// NewResponseHelper creates a new response helper
func NewResponseHelper() *ResponseHelper {
	return &ResponseHelper{}
}

// JSON writes JSON response with status code
func (h *ResponseHelper) JSON(w http.ResponseWriter, r *http.Request, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

// JSONOk writes JSON response with 200 status
func (h *ResponseHelper) JSONOk(w http.ResponseWriter, r *http.Request, data interface{}) {
	h.JSON(w, r, http.StatusOK, data)
}

// JSONError writes JSON error response
func (h *ResponseHelper) JSONError(w http.ResponseWriter, r *http.Request, status int, message string) {
	h.JSON(w, r, status, map[string]string{"error": message})
}

// Global instance for convenience
var Response = NewResponseHelper()
