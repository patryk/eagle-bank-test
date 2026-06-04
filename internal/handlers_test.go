package internal

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

type testRouter struct {
	mux *http.ServeMux
}

func newTestRouter(h *Handler) *testRouter {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/auth/login", h.Login)
	mux.HandleFunc("POST /v1/users", h.CreateUser)
	mux.HandleFunc("GET /v1/users/{userId}", AuthMiddleware(h.GetUser))
	mux.HandleFunc("PATCH /v1/users/{userId}", AuthMiddleware(h.UpdateUser))
	mux.HandleFunc("DELETE /v1/users/{userId}", AuthMiddleware(h.DeleteUser))
	mux.HandleFunc("POST /v1/accounts", AuthMiddleware(h.CreateAccount))
	mux.HandleFunc("GET /v1/accounts", AuthMiddleware(h.ListAccounts))
	mux.HandleFunc("GET /v1/accounts/{accountNumber}", AuthMiddleware(h.GetAccount))
	mux.HandleFunc("PATCH /v1/accounts/{accountNumber}", AuthMiddleware(h.UpdateAccount))
	mux.HandleFunc("DELETE /v1/accounts/{accountNumber}", AuthMiddleware(h.DeleteAccount))
	mux.HandleFunc("POST /v1/accounts/{accountNumber}/transactions", AuthMiddleware(h.CreateTransaction))
	mux.HandleFunc("GET /v1/accounts/{accountNumber}/transactions", AuthMiddleware(h.ListTransactions))
	mux.HandleFunc("GET /v1/accounts/{accountNumber}/transactions/{transactionId}", AuthMiddleware(h.GetTransaction))
	return &testRouter{mux}
}

func (r *testRouter) Serve(method, path, auth, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	r.mux.ServeHTTP(rec, req)
	return rec
}

func genAuth(userID string) string {
	InitAuth("test-secret")
	token, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userId": userID,
		"exp":    9999999999,
	}).SignedString(jwtSecret)
	return "Bearer " + token
}

func TestCreateUser(t *testing.T) {
	m := newMockStore()
	m.createUserFn = func(ctx context.Context, user *User, hash string) (*User, error) {
		return testUser("usr-created"), nil
	}
	r := newTestRouter(NewHandler(m))
	rec := r.Serve(http.MethodPost, "/v1/users", "", `{"name":"Test","address":{"line1":"1","town":"T","county":"C","postcode":"P"},"phoneNumber":"+441234","email":"t@example.com","password":"secret"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestCreateUserValidationMissingFields(t *testing.T) {
	r := newTestRouter(NewHandler(newMockStore()))
	rec := r.Serve(http.MethodPost, "/v1/users", "", `{}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
	var resp BadRequestErrorResponse
	json.NewDecoder(rec.Body).Decode(&resp)
	if len(resp.Details) == 0 {
		t.Fatal("expected validation errors")
	}
}

func TestLoginSuccess(t *testing.T) {
	m := newMockStore()
	m.getUserByEmailFn = func(ctx context.Context, email string) (*User, error) {
		u := testUser("usr-login")
		u.Email = email
		u.PasswordHash, _ = HashPassword("secret123")
		return u, nil
	}
	r := newTestRouter(NewHandler(m))
	rec := r.Serve(http.MethodPost, "/v1/auth/login", "", `{"email":"test@example.com","password":"secret123"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp LoginResponse
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp.Token == "" {
		t.Fatal("expected token")
	}
}

func TestLoginInvalidPassword(t *testing.T) {
	m := newMockStore()
	m.getUserByEmailFn = func(ctx context.Context, email string) (*User, error) {
		u := testUser("usr-login")
		u.Email = email
		u.PasswordHash, _ = HashPassword("secret123")
		return u, nil
	}
	r := newTestRouter(NewHandler(m))
	rec := r.Serve(http.MethodPost, "/v1/auth/login", "", `{"email":"test@example.com","password":"wrong"}`)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestLoginUserNotFound(t *testing.T) {
	r := newTestRouter(NewHandler(newMockStore()))
	rec := r.Serve(http.MethodPost, "/v1/auth/login", "", `{"email":"missing@example.com","password":"secret"}`)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestGetUserSuccess(t *testing.T) {
	m := newMockStore()
	m.getUserByIDFn = func(ctx context.Context, userID string) (*User, error) {
		return testUser("usr-123456"), nil
	}
	r := newTestRouter(NewHandler(m))
	rec := r.Serve(http.MethodGet, "/v1/users/usr-123456", genAuth("usr-123456"), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestGetUserSelfOnly(t *testing.T) {
	m := newMockStore()
	m.getUserByIDFn = func(ctx context.Context, userID string) (*User, error) {
		return testUser("usr-other"), nil
	}
	r := newTestRouter(NewHandler(m))
	rec := r.Serve(http.MethodGet, "/v1/users/usr-other", genAuth("usr-me"), "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
}

func TestGetUserNotFound(t *testing.T) {
	m := newMockStore()
	m.getUserByIDFn = func(ctx context.Context, userID string) (*User, error) {
		return nil, errors.New("not found")
	}
	r := newTestRouter(NewHandler(m))
	rec := r.Serve(http.MethodGet, "/v1/users/usr-missing", genAuth("usr-missing"), "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestUpdateUserSuccess(t *testing.T) {
	m := newMockStore()
	m.updateUserFn = func(ctx context.Context, userID string, req *UpdateUserRequest) (*User, error) {
		u := testUser(userID)
		if req.Name != nil {
			u.Name = *req.Name
		}
		return u, nil
	}
	r := newTestRouter(NewHandler(m))
	rec := r.Serve(http.MethodPatch, "/v1/users/usr-123", genAuth("usr-123"), `{"name":"New Name"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestDeleteUserConflict(t *testing.T) {
	m := newMockStore()
	m.deleteUserFn = func(ctx context.Context, userID string) error {
		return errors.New("user has associated accounts")
	}
	r := newTestRouter(NewHandler(m))
	rec := r.Serve(http.MethodDelete, "/v1/users/usr-123", genAuth("usr-123"), "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rec.Code)
	}
}

func TestCreateAccountSuccess(t *testing.T) {
	m := newMockStore()
	m.createAccountFn = func(ctx context.Context, userID string, req *CreateBankAccountRequest) (*Account, error) {
		return testAccount("01987654", userID), nil
	}
	r := newTestRouter(NewHandler(m))
	rec := r.Serve(http.MethodPost, "/v1/accounts", genAuth("usr-123"), `{"name":"New Account","accountType":"personal"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestCreateAccountBadType(t *testing.T) {
	r := newTestRouter(NewHandler(newMockStore()))
	rec := r.Serve(http.MethodPost, "/v1/accounts", genAuth("usr-123"), `{"name":"Bad","accountType":"business"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestGetAccountSuccess(t *testing.T) {
	m := newMockStore()
	m.getAccountByNumberFn = func(ctx context.Context, num string) (*Account, error) {
		return testAccount(num, "usr-123"), nil
	}
	r := newTestRouter(NewHandler(m))
	rec := r.Serve(http.MethodGet, "/v1/accounts/01000000", genAuth("usr-123"), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestGetAccountNotOwner(t *testing.T) {
	m := newMockStore()
	m.getAccountByNumberFn = func(ctx context.Context, num string) (*Account, error) {
		return testAccount(num, "usr-other"), nil
	}
	r := newTestRouter(NewHandler(m))
	rec := r.Serve(http.MethodGet, "/v1/accounts/01000000", genAuth("usr-me"), "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
}

func TestDeleteAccountNotOwner(t *testing.T) {
	m := newMockStore()
	m.getAccountByNumberFn = func(ctx context.Context, num string) (*Account, error) {
		return testAccount(num, "usr-other"), nil
	}
	r := newTestRouter(NewHandler(m))
	rec := r.Serve(http.MethodDelete, "/v1/accounts/01000000", genAuth("usr-me"), "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
}

func TestCreateTransactionCurrencyMismatch(t *testing.T) {
	m := newMockStore()
	m.getAccountByNumberFn = func(ctx context.Context, num string) (*Account, error) {
		return testAccount(num, "usr-123"), nil
	}
	m.createTransactionFn = func(ctx context.Context, userID, accountNumber string, req *CreateTransactionRequest) (*Transaction, error) {
		return nil, errors.New("currency mismatch")
	}
	r := newTestRouter(NewHandler(m))
	rec := r.Serve(http.MethodPost, "/v1/accounts/01000000/transactions", genAuth("usr-123"), `{"amount":100,"currency":"USD","type":"deposit"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestCreateTransactionInsufficientFunds(t *testing.T) {
	m := newMockStore()
	m.getAccountByNumberFn = func(ctx context.Context, num string) (*Account, error) {
		return testAccount(num, "usr-123"), nil
	}
	m.createTransactionFn = func(ctx context.Context, userID, accountNumber string, req *CreateTransactionRequest) (*Transaction, error) {
		return nil, errors.New("insufficient funds")
	}
	r := newTestRouter(NewHandler(m))
	rec := r.Serve(http.MethodPost, "/v1/accounts/01000000/transactions", genAuth("usr-123"), `{"amount":100,"currency":"GBP","type":"withdrawal"}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", rec.Code)
	}
}

func TestListTransactions(t *testing.T) {
	m := newMockStore()
	m.getAccountByNumberFn = func(ctx context.Context, num string) (*Account, error) {
		return testAccount(num, "usr-123"), nil
	}
	m.getTransactionsByAccountNumberFn = func(ctx context.Context, num string) ([]Transaction, error) {
		return []Transaction{*testTransaction("tan-abc", num, "usr-123")}, nil
	}
	r := newTestRouter(NewHandler(m))
	rec := r.Serve(http.MethodGet, "/v1/accounts/01000000/transactions", genAuth("usr-123"), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp ListTransactionsResponse
	json.NewDecoder(rec.Body).Decode(&resp)
	if len(resp.Transactions) != 1 {
		t.Fatalf("expected 1 transaction, got %d", len(resp.Transactions))
	}
}

func TestGetTransactionSuccess(t *testing.T) {
	m := newMockStore()
	m.getAccountByNumberFn = func(ctx context.Context, num string) (*Account, error) {
		return testAccount(num, "usr-123"), nil
	}
	m.getTransactionByIDFn = func(ctx context.Context, id string) (*Transaction, error) {
		return testTransaction(id, "01000000", "usr-123"), nil
	}
	r := newTestRouter(NewHandler(m))
	rec := r.Serve(http.MethodGet, "/v1/accounts/01000000/transactions/tan-abc", genAuth("usr-123"), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestGetTransactionWrongAccount(t *testing.T) {
	m := newMockStore()
	m.getAccountByNumberFn = func(ctx context.Context, num string) (*Account, error) {
		return testAccount(num, "usr-123"), nil
	}
	m.getTransactionByIDFn = func(ctx context.Context, id string) (*Transaction, error) {
		return testTransaction(id, "01999999", "usr-123"), nil
	}
	r := newTestRouter(NewHandler(m))
	rec := r.Serve(http.MethodGet, "/v1/accounts/01000000/transactions/tan-abc", genAuth("usr-123"), "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}
