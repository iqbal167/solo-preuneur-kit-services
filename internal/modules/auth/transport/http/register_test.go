package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iqbal167/solo-preuneur-kit-services/internal/modules/auth/service"
	"github.com/stretchr/testify/assert"
)

func TestRegisterValidation(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    map[string]interface{}
		expectedStatus int
		expectedError  string
	}{
		{
			name: "invalid email",
			requestBody: map[string]interface{}{
				"email":    "invalid-email",
				"password": "password123",
				"name":     "Test User",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Field validation for 'Email' failed on the 'email' tag",
		},
		{
			name: "missing password",
			requestBody: map[string]interface{}{
				"email": "test@example.com",
				"name":  "Test User",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Field validation for 'Password' failed on the 'required' tag",
		},
		{
			name: "missing name",
			requestBody: map[string]interface{}{
				"email":    "test@example.com",
				"password": "password123",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Field validation for 'Name' failed on the 'required' tag",
		},
		{
			name: "short password",
			requestBody: map[string]interface{}{
				"email":    "test@example.com",
				"password": "123",
				"name":     "Test User",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Field validation for 'Password' failed on the 'min' tag",
		},
		{
			name: "short name",
			requestBody: map[string]interface{}{
				"email":    "test@example.com",
				"password": "password123",
				"name":     "A",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Field validation for 'Name' failed on the 'min' tag",
		},
		{
			name: "empty email",
			requestBody: map[string]interface{}{
				"email":    "",
				"password": "password123",
				"name":     "Test User",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Field validation for 'Email' failed on the 'required' tag",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a minimal auth service (will fail on actual register call, but that's ok for validation tests)
			authService := service.NewAuthService(nil, nil, nil)
			handler := NewAuthHandler(authService)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			handler.Register(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Contains(t, response["error"].(string), tt.expectedError)
			}
		})
	}
}

func TestRegisterInvalidJSON(t *testing.T) {
	authService := service.NewAuthService(nil, nil, nil)
	handler := NewAuthHandler(authService)

	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBuffer([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	handler.Register(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Contains(t, response["error"].(string), "Invalid request body")
}

func TestRegisterEmptyBody(t *testing.T) {
	authService := service.NewAuthService(nil, nil, nil)
	handler := NewAuthHandler(authService)

	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBuffer([]byte("")))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	handler.Register(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Contains(t, response["error"].(string), "Invalid request body")
}
