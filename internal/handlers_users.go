package internal

import (
	"encoding/json"
	"net/http"
	"strings"
)

type Handler struct {
	DB Store
}

func NewHandler(db Store) *Handler {
	return &Handler{DB: db}
}

func (h *Handler) validateCreateUser(req *CreateUserRequest) []FieldError {
	var errors []FieldError
	if strings.TrimSpace(req.Name) == "" {
		errors = append(errors, FieldError{Field: "name", Message: "Name is required", Type: "required"})
	}
	if strings.TrimSpace(req.Address.Line1) == "" {
		errors = append(errors, FieldError{Field: "address.line1", Message: "Address line1 is required", Type: "required"})
	}
	if strings.TrimSpace(req.Address.Town) == "" {
		errors = append(errors, FieldError{Field: "address.town", Message: "Town is required", Type: "required"})
	}
	if strings.TrimSpace(req.Address.County) == "" {
		errors = append(errors, FieldError{Field: "address.county", Message: "County is required", Type: "required"})
	}
	if strings.TrimSpace(req.Address.Postcode) == "" {
		errors = append(errors, FieldError{Field: "address.postcode", Message: "Postcode is required", Type: "required"})
	}
	if strings.TrimSpace(req.PhoneNumber) == "" {
		errors = append(errors, FieldError{Field: "phoneNumber", Message: "Phone number is required", Type: "required"})
	} else if !ValidPhoneNumber(req.PhoneNumber) {
		errors = append(errors, FieldError{Field: "phoneNumber", Message: "Invalid phone number format", Type: "format"})
	}
	if strings.TrimSpace(req.Email) == "" {
		errors = append(errors, FieldError{Field: "email", Message: "Email is required", Type: "required"})
	} else if !ValidEmail(req.Email) {
		errors = append(errors, FieldError{Field: "email", Message: "Invalid email format", Type: "format"})
	}
	if strings.TrimSpace(req.Password) == "" {
		errors = append(errors, FieldError{Field: "password", Message: "Password is required", Type: "required"})
	}
	return errors
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONBadRequest(w, WrapBadRequestErrors([]FieldError{
			{Field: "body", Message: "Invalid JSON body", Type: "format"},
		}))
		return
	}

	if errs := h.validateCreateUser(&req); len(errs) > 0 {
		JSONBadRequest(w, WrapBadRequestErrors(errs))
		return
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "An unexpected error occurred")
		return
	}

	user := &User{
		Name:        req.Name,
		Address:     req.Address,
		PhoneNumber: req.PhoneNumber,
		Email:       req.Email,
	}

	created, err := h.DB.CreateUser(r.Context(), user, hash)
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "An unexpected error occurred")
		return
	}

	// Don't return password hash
	created.PasswordHash = ""
	JSONResponse(w, http.StatusCreated, created)
}

func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request, userID string) {
	requestedUserID := r.PathValue("userId")
	if !ValidUserID(requestedUserID) {
		JSONBadRequest(w, NewBadRequestError("userId", "Invalid userId format"))
		return
	}

	if userID != requestedUserID {
		JSONError(w, http.StatusForbidden, "The user is not allowed to access the user")
		return
	}

	user, err := h.DB.GetUserByID(r.Context(), requestedUserID)
	if err != nil {
		JSONError(w, http.StatusNotFound, "User was not found")
		return
	}

	user.PasswordHash = ""
	JSONResponse(w, http.StatusOK, user)
}

func (h *Handler) validateUpdateUser(req *UpdateUserRequest) []FieldError {
	var errors []FieldError
	if req.PhoneNumber != nil && !ValidPhoneNumber(*req.PhoneNumber) {
		errors = append(errors, FieldError{Field: "phoneNumber", Message: "Invalid phone number format", Type: "format"})
	}
	if req.Email != nil && !ValidEmail(*req.Email) {
		errors = append(errors, FieldError{Field: "email", Message: "Invalid email format", Type: "format"})
	}
	if req.Address != nil {
		if req.Address.Line1 == "" {
			errors = append(errors, FieldError{Field: "address.line1", Message: "Address line1 is required", Type: "required"})
		}
		if req.Address.Town == "" {
			errors = append(errors, FieldError{Field: "address.town", Message: "Town is required", Type: "required"})
		}
		if req.Address.County == "" {
			errors = append(errors, FieldError{Field: "address.county", Message: "County is required", Type: "required"})
		}
		if req.Address.Postcode == "" {
			errors = append(errors, FieldError{Field: "address.postcode", Message: "Postcode is required", Type: "required"})
		}
	}
	return errors
}

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request, userID string) {
	requestedUserID := r.PathValue("userId")
	if !ValidUserID(requestedUserID) {
		JSONBadRequest(w, NewBadRequestError("userId", "Invalid userId format"))
		return
	}

	if userID != requestedUserID {
		JSONError(w, http.StatusForbidden, "The user is not allowed to access the user")
		return
	}

	var req UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONBadRequest(w, WrapBadRequestErrors([]FieldError{
			{Field: "body", Message: "Invalid JSON body", Type: "format"},
		}))
		return
	}

	if errs := h.validateUpdateUser(&req); len(errs) > 0 {
		JSONBadRequest(w, WrapBadRequestErrors(errs))
		return
	}

	user, err := h.DB.UpdateUser(r.Context(), requestedUserID, &req)
	if err != nil {
		JSONError(w, http.StatusNotFound, "User was not found")
		return
	}

	user.PasswordHash = ""
	JSONResponse(w, http.StatusOK, user)
}

func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request, userID string) {
	requestedUserID := r.PathValue("userId")
	if !ValidUserID(requestedUserID) {
		JSONBadRequest(w, NewBadRequestError("userId", "Invalid userId format"))
		return
	}

	if userID != requestedUserID {
		JSONError(w, http.StatusForbidden, "The user is not allowed to access the user")
		return
	}

	if err := h.DB.DeleteUser(r.Context(), requestedUserID); err != nil {
		if strings.Contains(err.Error(), "user has associated accounts") {
			JSONError(w, http.StatusConflict, "A user cannot be deleted when they are associated with a bank account")
			return
		}
		JSONError(w, http.StatusNotFound, "User was not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
