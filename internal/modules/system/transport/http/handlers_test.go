package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iqbal167/solo-preuneur-kit-services/internal/config"
	"github.com/iqbal167/solo-preuneur-kit-services/pkg/router"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSystemHandler_Routes(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		path           string
		config         *config.Config
		expectedStatus int
		expectedFields []string
	}{
		{
			name:   "info handler success",
			method: http.MethodGet,
			path:   "/",
			config: &config.Config{
				App: config.AppConfig{
					Name:    "test-app",
					Version: "1.0.0",
				},
			},
			expectedStatus: http.StatusOK,
			expectedFields: []string{"status", "data"},
		},
		{
			name:           "health handler success",
			method:         http.MethodGet,
			path:           "/health",
			config:         &config.Config{},
			expectedStatus: http.StatusOK,
			expectedFields: []string{"status", "timestamp", "services"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewSystemHandler(tt.config, nil)

			// Create router using factory
			factory := router.NewFactory()
			r := factory.CreateDefault()

			// Register routes manually for testing
			r.GET("/", handler.InfoHandler)
			r.GET("/health", handler.HealthHandler)

			req := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)

			for _, field := range tt.expectedFields {
				assert.Contains(t, response, field)
			}

			// Specific assertions for info endpoint
			if tt.path == "/" {
				assert.Equal(t, "success", response["status"])
				data := response["data"].(map[string]interface{})
				assert.Equal(t, "test-app", data["app_name"])
				assert.Equal(t, "1.0.0", data["version"])
			}

			// Specific assertions for health endpoint
			if tt.path == "/health" {
				assert.Equal(t, "healthy", response["status"])
			}
		})
	}
}
