package internal

import (
	"encoding/json"
	"net/http"
)

func (h *Handler) validateCreateTransaction(req *CreateTransactionRequest) []FieldError {
	var errors []FieldError
	if req.Amount <= 0 {
		errors = append(errors, FieldError{Field: "amount", Message: "Amount must be greater than zero", Type: "invalid"})
	}
	if req.Currency != "GBP" {
		errors = append(errors, FieldError{Field: "currency", Message: "Currency must be GBP", Type: "invalid"})
	}
	if req.Type != "deposit" && req.Type != "withdrawal" {
		errors = append(errors, FieldError{Field: "type", Message: "Type must be deposit or withdrawal", Type: "invalid"})
	}
	return errors
}

func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request, userID string) {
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
		JSONError(w, http.StatusForbidden, "The user is not allowed to create transaction on this account")
		return
	}

	var req CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONBadRequest(w, WrapBadRequestErrors([]FieldError{
			{Field: "body", Message: "Invalid JSON body", Type: "format"},
		}))
		return
	}

	if errs := h.validateCreateTransaction(&req); len(errs) > 0 {
		JSONBadRequest(w, WrapBadRequestErrors(errs))
		return
	}

	transaction, err := h.DB.CreateTransaction(r.Context(), userID, accountNumber, &req)
	if err != nil {
		if err.Error() == "currency mismatch" {
			JSONBadRequest(w, NewBadRequestError("currency", "Transaction currency must match account currency"))
			return
		}
		if err.Error() == "insufficient funds" {
			JSONError(w, http.StatusUnprocessableEntity, "Insufficient funds to process transaction")
			return
		}
		JSONError(w, http.StatusInternalServerError, "An unexpected error occurred")
		return
	}

	JSONResponse(w, http.StatusCreated, transaction)
}

func (h *Handler) ListTransactions(w http.ResponseWriter, r *http.Request, userID string) {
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
		JSONError(w, http.StatusForbidden, "The user is not allowed to access the transactions")
		return
	}

	transactions, err := h.DB.GetTransactionsByAccountNumber(r.Context(), accountNumber)
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "An unexpected error occurred")
		return
	}

	if transactions == nil {
		transactions = []Transaction{}
	}

	JSONResponse(w, http.StatusOK, ListTransactionsResponse{Transactions: transactions})
}

func (h *Handler) GetTransaction(w http.ResponseWriter, r *http.Request, userID string) {
	accountNumber := r.PathValue("accountNumber")
	if !ValidAccountNumber(accountNumber) {
		JSONBadRequest(w, NewBadRequestError("accountNumber", "Invalid accountNumber format"))
		return
	}

	transactionID := r.PathValue("transactionId")
	if !ValidTransactionID(transactionID) {
		JSONBadRequest(w, NewBadRequestError("transactionId", "Invalid transactionId format"))
		return
	}

	account, err := h.DB.GetAccountByNumber(r.Context(), accountNumber)
	if err != nil {
		JSONError(w, http.StatusNotFound, "Bank account was not found")
		return
	}

	if account.UserID != userID {
		JSONError(w, http.StatusForbidden, "The user is not allowed to access the transaction")
		return
	}

	transaction, err := h.DB.GetTransactionByID(r.Context(), transactionID)
	if err != nil {
		JSONError(w, http.StatusNotFound, "Transaction was not found")
		return
	}

	// Double check the transaction belongs to the specifies account
	if transaction.AccountNumber != accountNumber {
		JSONError(w, http.StatusNotFound, "Transaction is not associated with the accountNumber specified")
		return
	}

	JSONResponse(w, http.StatusOK, transaction)
}
