//go:build integration

package internal

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"database/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pressly/goose/v3"
)

var testDB *DB

func TestMain(m *testing.M) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://eagle:bank123@localhost:5432/eaglebank?sslmode=disable"
	}

	// Wait for DB
	for i := 0; i < 30; i++ {
		pool, err := pgxpool.New(context.Background(), dbURL)
		if err == nil {
			pool.Close()
			break
		}
		time.Sleep(1 * time.Second)
	}

	// Run migrations
	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		fmt.Printf("failed to open db: %v\n", err)
		os.Exit(1)
	}
	goose.SetDialect("postgres")
	if err := goose.Up(db, "../migrations"); err != nil {
		fmt.Printf("migration failed: %v\n", err)
		os.Exit(1)
	}
	db.Close()

	ctx := context.Background()
	testDB, err = NewDB(ctx, dbURL)
	if err != nil {
		fmt.Printf("failed to create DB: %v\n", err)
		os.Exit(1)
	}
	defer testDB.Close()

	InitAuth("integration-test-secret")

	os.Exit(m.Run())
}

func setupHandler(t *testing.T) *httptest.Server {
	h := NewHandler(testDB)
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
	return httptest.NewServer(mux)
}

func authHeaderFor(userID string) string {
	token, _ := GenerateToken(userID)
	return "Bearer " + token
}

func TestIntegrationFullFlow(t *testing.T) {
	srv := setupHandler(t)
	defer srv.Close()

	client := srv.Client()
	base := srv.URL

	// 1. Create user
	userBody := `{"name":"Integration","address":{"line1":"1","town":"T","county":"C","postcode":"P"},"phoneNumber":"+441234","email":"int@test.com","password":"secret"}`
	resp, err := client.Post(base+"/v1/users", "application/json", bytes.NewReader([]byte(userBody)))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create user: expected 201, got %d", resp.StatusCode)
	}
	var user User
	json.NewDecoder(resp.Body).Decode(&user)
	resp.Body.Close()
	if !ValidUserID(user.ID) {
		t.Fatalf("invalid user id: %s", user.ID)
	}

	// 2. Login
	loginBody := `{"email":"int@test.com","password":"secret"}`
	resp, err = client.Post(base+"/v1/auth/login", "application/json", bytes.NewReader([]byte(loginBody)))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login: expected 200, got %d", resp.StatusCode)
	}
	var loginResp LoginResponse
	json.NewDecoder(resp.Body).Decode(&loginResp)
	resp.Body.Close()
	if loginResp.Token == "" {
		t.Fatal("expected token")
	}

	// 3. Get user
	req, _ := http.NewRequest(http.MethodGet, base+"/v1/users/"+user.ID, nil)
	req.Header.Set("Authorization", authHeaderFor(user.ID))
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get user: expected 200, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// 4. Create account
	req, _ = http.NewRequest(http.MethodPost, base+"/v1/accounts", bytes.NewReader([]byte(`{"name":"Test Account","accountType":"personal"}`)))
	req.Header.Set("Authorization", authHeaderFor(user.ID))
	req.Header.Set("Content-Type", "application/json")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create account: expected 201, got %d", resp.StatusCode)
	}
	var account Account
	json.NewDecoder(resp.Body).Decode(&account)
	resp.Body.Close()
	if !ValidAccountNumber(account.AccountNumber) {
		t.Fatalf("invalid account number: %s", account.AccountNumber)
	}

	// 5. Deposit
	deposit := `{"amount":500,"currency":"GBP","type":"deposit","reference":"Test deposit"}`
	req, _ = http.NewRequest(http.MethodPost, base+"/v1/accounts/"+account.AccountNumber+"/transactions", bytes.NewReader([]byte(deposit)))
	req.Header.Set("Authorization", authHeaderFor(user.ID))
	req.Header.Set("Content-Type", "application/json")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		t.Fatalf("deposit: expected 201, got %d: %s", resp.StatusCode, string(b))
	}
	resp.Body.Close()

	// 6. Withdraw
	withdraw := `{"amount":100,"currency":"GBP","type":"withdrawal","reference":"Test withdrawal"}`
	req, _ = http.NewRequest(http.MethodPost, base+"/v1/accounts/"+account.AccountNumber+"/transactions", bytes.NewReader([]byte(withdraw)))
	req.Header.Set("Authorization", authHeaderFor(user.ID))
	req.Header.Set("Content-Type", "application/json")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		t.Fatalf("withdraw: expected 201, got %d: %s", resp.StatusCode, string(b))
	}
	resp.Body.Close()

	// 7. Check balance updated
	req, _ = http.NewRequest(http.MethodGet, base+"/v1/accounts/"+account.AccountNumber, nil)
	req.Header.Set("Authorization", authHeaderFor(user.ID))
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	json.NewDecoder(resp.Body).Decode(&account)
	resp.Body.Close()
	if account.Balance != 400.00 {
		t.Fatalf("expected balance 400, got %.2f", account.Balance)
	}

	// 8. List transactions
	req, _ = http.NewRequest(http.MethodGet, base+"/v1/accounts/"+account.AccountNumber+"/transactions", nil)
	req.Header.Set("Authorization", authHeaderFor(user.ID))
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var txList ListTransactionsResponse
	json.NewDecoder(resp.Body).Decode(&txList)
	resp.Body.Close()
	if len(txList.Transactions) != 2 {
		t.Fatalf("expected 2 transactions, got %d", len(txList.Transactions))
	}

	// 9. Withdraw too much (insufficient funds)
	withdrawBig := `{"amount":999,"currency":"GBP","type":"withdrawal","reference":"Too much"}`
	req, _ = http.NewRequest(http.MethodPost, base+"/v1/accounts/"+account.AccountNumber+"/transactions", bytes.NewReader([]byte(withdrawBig)))
	req.Header.Set("Authorization", authHeaderFor(user.ID))
	req.Header.Set("Content-Type", "application/json")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// 10. Wrong currency
	wrongCurr := `{"amount":10,"currency":"USD","type":"deposit","reference":"Wrong currency"}`
	req, _ = http.NewRequest(http.MethodPost, base+"/v1/accounts/"+account.AccountNumber+"/transactions", bytes.NewReader([]byte(wrongCurr)))
	req.Header.Set("Authorization", authHeaderFor(user.ID))
	req.Header.Set("Content-Type", "application/json")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for currency mismatch, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestIntegrationSoftDelete(t *testing.T) {
	srv := setupHandler(t)
	defer srv.Close()

	client := srv.Client()
	base := srv.URL

	// Create user
	userBody := `{"name":"Del","address":{"line1":"1","town":"T","county":"C","postcode":"P"},"phoneNumber":"+441234","email":"del@test.com","password":"secret"}`
	resp, _ := client.Post(base+"/v1/users", "application/json", bytes.NewReader([]byte(userBody)))
	var user User
	json.NewDecoder(resp.Body).Decode(&user)
	resp.Body.Close()

	// Create account
	req, _ := http.NewRequest(http.MethodPost, base+"/v1/accounts", bytes.NewReader([]byte(`{"name":"Acc","accountType":"personal"}`)))
	req.Header.Set("Authorization", authHeaderFor(user.ID))
	req.Header.Set("Content-Type", "application/json")
	resp, _ = client.Do(req)
	var account Account
	json.NewDecoder(resp.Body).Decode(&account)
	resp.Body.Close()

	// Try delete user -> conflict (has accounts)
	req, _ = http.NewRequest(http.MethodDelete, base+"/v1/users/"+user.ID, nil)
	req.Header.Set("Authorization", authHeaderFor(user.ID))
	resp, _ = client.Do(req)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// Delete account (soft)
	req, _ = http.NewRequest(http.MethodDelete, base+"/v1/accounts/"+account.AccountNumber, nil)
	req.Header.Set("Authorization", authHeaderFor(user.ID))
	resp, _ = client.Do(req)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// Account should not be visible anymore
	req, _ = http.NewRequest(http.MethodGet, base+"/v1/accounts/"+account.AccountNumber, nil)
	req.Header.Set("Authorization", authHeaderFor(user.ID))
	resp, _ = client.Do(req)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for soft-deleted account, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// Now delete user should succeed
	req, _ = http.NewRequest(http.MethodDelete, base+"/v1/users/"+user.ID, nil)
	req.Header.Set("Authorization", authHeaderFor(user.ID))
	resp, _ = client.Do(req)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestIntegrationTransactionImmutability(t *testing.T) {
	srv := setupHandler(t)
	defer srv.Close()

	client := srv.Client()
	base := srv.URL

	// Create user
	userBody := `{"name":"Imm","address":{"line1":"1","town":"T","county":"C","postcode":"P"},"phoneNumber":"+441234","email":"imm@test.com","password":"secret"}`
	resp, _ := client.Post(base+"/v1/users", "application/json", bytes.NewReader([]byte(userBody)))
	var user User
	json.NewDecoder(resp.Body).Decode(&user)
	resp.Body.Close()

	// Create account
	req, _ := http.NewRequest(http.MethodPost, base+"/v1/accounts", bytes.NewReader([]byte(`{"name":"Acc","accountType":"personal"}`)))
	req.Header.Set("Authorization", authHeaderFor(user.ID))
	req.Header.Set("Content-Type", "application/json")
	resp, _ = client.Do(req)
	var account Account
	json.NewDecoder(resp.Body).Decode(&account)
	resp.Body.Close()

	// Create transaction
	deposit := `{"amount":100,"currency":"GBP","type":"deposit","reference":"Immutable"}`
	req, _ = http.NewRequest(http.MethodPost, base+"/v1/accounts/"+account.AccountNumber+"/transactions", bytes.NewReader([]byte(deposit)))
	req.Header.Set("Authorization", authHeaderFor(user.ID))
	req.Header.Set("Content-Type", "application/json")
	resp, _ = client.Do(req)
	var tx Transaction
	json.NewDecoder(resp.Body).Decode(&tx)
	resp.Body.Close()

	// Direct SQL update should fail due to trigger
	var tID string
	err := testDB.pool.QueryRow(context.Background(), `SELECT id FROM transactions WHERE id = $1`, tx.ID).Scan(&tID)
	if err != nil {
		t.Fatal("transaction not found in db")
	}

	_, err = testDB.pool.Exec(context.Background(), `UPDATE transactions SET amount = 999 WHERE id = $1`, tID)
	if err == nil {
		t.Fatal("expected error updating transaction, but none occurred")
	}
}
