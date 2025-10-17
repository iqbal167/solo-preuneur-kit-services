package http

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/iqbal167/solo-preuneur-kit-services/internal/config"
	"github.com/iqbal167/solo-preuneur-kit-services/pkg/router"
)

type SystemHandler struct {
	config *config.Config
	db     *sql.DB
}

func NewSystemHandler(config *config.Config, db *sql.DB) *SystemHandler {
	return &SystemHandler{
		config: config,
		db:     db,
	}
}

func (h *SystemHandler) HealthHandler(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now(),
		"services":  make(map[string]string),
	}

	// Check database
	if h.db != nil {
		if err := h.db.Ping(); err != nil {
			response["status"] = "unhealthy"
			response["services"].(map[string]string)["database"] = "unhealthy"
			router.Response.JSON(w, r, http.StatusServiceUnavailable, response)
			return
		} else {
			response["services"].(map[string]string)["database"] = "healthy"
		}
	}

	router.Response.JSONOk(w, r, response)
}

func (h *SystemHandler) InfoHandler(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status": "success",
		"data": map[string]string{
			"app_name": h.config.App.Name,
			"version":  h.config.App.Version,
		},
	}
	router.Response.JSONOk(w, r, response)
}
