package internal

import (
	"encoding/json"
	"net/http"
	"strings"
)

// Auth handlers

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONBadRequest(w, WrapBadRequestErrors([]FieldError{
			{Field: "body", Message: "Invalid JSON body", Type: "format"},
		}))
		return
	}

	if strings.TrimSpace(req.Email) == "" {
		JSONBadRequest(w, NewBadRequestError("email", "Email is required"))
		return
	}
	if strings.TrimSpace(req.Password) == "" {
		JSONBadRequest(w, NewBadRequestError("password", "Password is required"))
		return
	}

	user, err := h.DB.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		JSONError(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	if !CheckPasswordHash(req.Password, user.PasswordHash) {
		JSONError(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	token, err := GenerateToken(user.ID)
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "An unexpected error occurred")
		return
	}

	JSONResponse(w, http.StatusOK, LoginResponse{Token: token})
}
