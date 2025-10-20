package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/modules/auth/service"
	"github.com/iqbal167/solo-preuneur-kit-services/pkg/router"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type AuthHandler struct {
	authService *service.AuthService
	validator   *validator.Validate
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		validator:   validator.New(),
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	tracer := otel.Tracer("auth-handler")
	ctx, span := tracer.Start(r.Context(), "auth.handler.register",
		trace.WithAttributes(
			attribute.String("handler", "register"),
			attribute.String("method", r.Method),
		),
	)
	defer span.End()

	fmt.Printf("🔍 Creating span: auth.handler.register\n")

	var req service.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "invalid request body")
		router.Response.JSONError(w, r, http.StatusBadRequest, "Invalid request body")
		return
	}

	span.SetAttributes(attribute.String("user.email", req.Email))

	if err := h.validator.Struct(&req); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "validation failed")
		router.Response.JSONError(w, r, http.StatusBadRequest, err.Error())
		return
	}

	tokens, err := h.authService.Register(ctx, &req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "registration failed")
		router.Response.JSONError(w, r, http.StatusBadRequest, err.Error())
		return
	}

	span.SetStatus(codes.Ok, "registration successful")
	router.Response.JSON(w, r, http.StatusCreated, map[string]interface{}{
		"message": "User registered successfully",
		"data":    tokens,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	tracer := otel.Tracer("auth-handler")
	ctx, span := tracer.Start(r.Context(), "auth.handler.login",
		trace.WithAttributes(
			attribute.String("handler", "login"),
			attribute.String("method", r.Method),
		),
	)
	defer span.End()

	var req service.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "invalid request body")
		router.Response.JSONError(w, r, http.StatusBadRequest, "Invalid request body")
		return
	}

	span.SetAttributes(attribute.String("user.email", req.Email))

	if err := h.validator.Struct(&req); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "validation failed")
		router.Response.JSONError(w, r, http.StatusBadRequest, err.Error())
		return
	}

	tokens, err := h.authService.Login(ctx, &req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "login failed")
		router.Response.JSONError(w, r, http.StatusUnauthorized, err.Error())
		return
	}

	span.SetStatus(codes.Ok, "login successful")
	router.Response.JSON(w, r, http.StatusOK, map[string]interface{}{
		"message": "Login successful",
		"data":    tokens,
	})
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req service.RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		router.Response.JSONError(w, r, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		router.Response.JSONError(w, r, http.StatusBadRequest, err.Error())
		return
	}

	tokens, err := h.authService.RefreshToken(r.Context(), &req)
	if err != nil {
		router.Response.JSONError(w, r, http.StatusUnauthorized, err.Error())
		return
	}

	router.Response.JSON(w, r, http.StatusOK, map[string]interface{}{
		"message": "Token refreshed successfully",
		"data":    tokens,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Extract tokens from request
	accessToken := h.extractTokenFromHeader(r)
	if accessToken == "" {
		router.Response.JSONError(w, r, http.StatusBadRequest, "Access token required")
		return
	}

	// Get user from token
	user, err := h.authService.GetUserFromToken(r.Context(), accessToken)
	if err != nil {
		router.Response.JSONError(w, r, http.StatusUnauthorized, "Invalid token")
		return
	}

	// Get refresh token from body (optional)
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	if err := h.authService.Logout(r.Context(), accessToken, req.RefreshToken, user.ID); err != nil {
		router.Response.JSONError(w, r, http.StatusInternalServerError, "Failed to logout")
		return
	}

	router.Response.JSON(w, r, http.StatusOK, map[string]interface{}{
		"message": "Logout successful",
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	accessToken := h.extractTokenFromHeader(r)
	if accessToken == "" {
		router.Response.JSONError(w, r, http.StatusUnauthorized, "Access token required")
		return
	}

	user, err := h.authService.GetUserFromToken(r.Context(), accessToken)
	if err != nil {
		router.Response.JSONError(w, r, http.StatusUnauthorized, "Invalid token")
		return
	}

	router.Response.JSON(w, r, http.StatusOK, map[string]interface{}{
		"message": "User profile retrieved",
		"data":    user,
	})
}

func (h *AuthHandler) extractTokenFromHeader(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return ""
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return ""
	}

	return parts[1]
}
