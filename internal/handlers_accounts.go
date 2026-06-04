package internal

import (
	"encoding/json"
	"net/http"
	"strings"
)

func (h *Handler) validateCreateAccount(req *CreateBankAccountRequest) []FieldError {
	var errors []FieldError
	if strings.TrimSpace(req.Name) == "" {
		errors = append(errors, FieldError{Field: "name", Message: "Name is required", Type: "required"})
	}
	if req.AccountType != "personal" {
		errors = append(errors, FieldError{Field: "accountType", Message: "accountType must be personal", Type: "invalid"})
	}
	return errors
}

func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request, userID string) {
	var req CreateBankAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONBadRequest(w, WrapBadRequestErrors([]FieldError{
			{Field: "body", Message: "Invalid JSON body", Type: "format"},
		}))
		return
	}

	if errs := h.validateCreateAccount(&req); len(errs) > 0 {
		JSONBadRequest(w, WrapBadRequestErrors(errs))
		return
	}

	account, err := h.DB.CreateAccount(r.Context(), userID, &req)
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "An unexpected error occurred")
		return
	}

	JSONResponse(w, http.StatusCreated, account)
}

func (h *Handler) ListAccounts(w http.ResponseWriter, r *http.Request, userID string) {
	accounts, err := h.DB.GetAccountsByUserID(r.Context(), userID)
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "An unexpected error occurred")
		return
	}

	// Make sure we return an empty array instead of null in JSON
	if accounts == nil {
		accounts = []Account{}
	}

	JSONResponse(w, http.StatusOK, ListBankAccountsResponse{Accounts: accounts})
}

func (h *Handler) GetAccount(w http.ResponseWriter, r *http.Request, userID string) {
	accountNumber := r.PathValue("accountNumber")
	if !ValidAccountNumber(accountNumber) {
		JSONBadRequest(w, NewBadRequestError("accountNumber", "Invalid accountNumber format"))
		return
	}

	account, err := h.DB.GetAccountByNumber(r.Context(), accountNumber)
	if err != nil {
		JSONError(w, http.StatusNotFound, "Bank account was not found")
		return
	}

	if account.UserID != userID {
		JSONError(w, http.StatusForbidden, "The user is not allowed to access the bank account details")
		return
	}

	JSONResponse(w, http.StatusOK, account)
}

func (h *Handler) validateUpdateAccount(req *UpdateBankAccountRequest) []FieldError {
	var errors []FieldError
	if req.AccountType != nil && *req.AccountType != "personal" {
		errors = append(errors, FieldError{Field: "accountType", Message: "accountType must be personal", Type: "invalid"})
	}
	return errors
}

func (h *Handler) UpdateAccount(w http.ResponseWriter, r *http.Request, userID string) {
	accountNumber := r.PathValue("accountNumber")
	if !ValidAccountNumber(accountNumber) {
		JSONBadRequest(w, NewBadRequestError("accountNumber", "Invalid accountNumber format"))
		return
	}

	account, err := h.DB.GetAccountByNumber(r.Context(), accountNumber)
	if err != nil {
		JSONError(w, http.StatusNotFound, "Bank account was not found")
		return
	}

	if account.UserID != userID {
		JSONError(w, http.StatusForbidden, "The user is not allowed to update the bank account details")
		return
	}

	var req UpdateBankAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONBadRequest(w, WrapBadRequestErrors([]FieldError{
			{Field: "body", Message: "Invalid JSON body", Type: "format"},
		}))
		return
	}

	if errs := h.validateUpdateAccount(&req); len(errs) > 0 {
		JSONBadRequest(w, WrapBadRequestErrors(errs))
		return
	}

	updated, err := h.DB.UpdateAccount(r.Context(), accountNumber, &req)
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "An unexpected error occurred")
		return
	}

	JSONResponse(w, http.StatusOK, updated)
}

func (h *Handler) DeleteAccount(w http.ResponseWriter, r *http.Request, userID string) {
	accountNumber := r.PathValue("accountNumber")
	if !ValidAccountNumber(accountNumber) {
		JSONBadRequest(w, NewBadRequestError("accountNumber", "Invalid accountNumber format"))
		return
	}

	account, err := h.DB.GetAccountByNumber(r.Context(), accountNumber)
	if err != nil {
		JSONError(w, http.StatusNotFound, "Bank account was not found")
		return
	}

	if account.UserID != userID {
		JSONError(w, http.StatusForbidden, "The user is not allowed to delete the bank account details")
		return
	}

	if err := h.DB.DeleteAccount(r.Context(), accountNumber); err != nil {
		JSONError(w, http.StatusInternalServerError, "An unexpected error occurred")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
