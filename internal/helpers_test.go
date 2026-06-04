package internal

import (
	"context"
	"errors"
	"time"
)

// mockStore implements Store for unit testing.
type mockStore struct {
	createUserFn                     func(ctx context.Context, user *User, passwordHash string) (*User, error)
	getUserByIDFn                    func(ctx context.Context, userID string) (*User, error)
	getUserByEmailFn                 func(ctx context.Context, email string) (*User, error)
	updateUserFn                     func(ctx context.Context, userID string, req *UpdateUserRequest) (*User, error)
	deleteUserFn                     func(ctx context.Context, userID string) error
	createAccountFn                  func(ctx context.Context, userID string, req *CreateBankAccountRequest) (*Account, error)
	getAccountsByUserIDFn            func(ctx context.Context, userID string) ([]Account, error)
	getAccountByNumberFn             func(ctx context.Context, accountNumber string) (*Account, error)
	updateAccountFn                  func(ctx context.Context, accountNumber string, req *UpdateBankAccountRequest) (*Account, error)
	deleteAccountFn                  func(ctx context.Context, accountNumber string) error
	createTransactionFn              func(ctx context.Context, userID, accountNumber string, req *CreateTransactionRequest) (*Transaction, error)
	getTransactionsByAccountNumberFn func(ctx context.Context, accountNumber string) ([]Transaction, error)
	getTransactionByIDFn             func(ctx context.Context, transactionID string) (*Transaction, error)
}

func (m *mockStore) CreateUser(ctx context.Context, user *User, hash string) (*User, error) {
	return m.createUserFn(ctx, user, hash)
}

func (m *mockStore) GetUserByID(ctx context.Context, userID string) (*User, error) {
	return m.getUserByIDFn(ctx, userID)
}

func (m *mockStore) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	return m.getUserByEmailFn(ctx, email)
}

func (m *mockStore) UpdateUser(ctx context.Context, userID string, req *UpdateUserRequest) (*User, error) {
	return m.updateUserFn(ctx, userID, req)
}

func (m *mockStore) DeleteUser(ctx context.Context, userID string) error {
	return m.deleteUserFn(ctx, userID)
}

func (m *mockStore) CreateAccount(ctx context.Context, userID string, req *CreateBankAccountRequest) (*Account, error) {
	return m.createAccountFn(ctx, userID, req)
}

func (m *mockStore) GetAccountsByUserID(ctx context.Context, userID string) ([]Account, error) {
	return m.getAccountsByUserIDFn(ctx, userID)
}

func (m *mockStore) GetAccountByNumber(ctx context.Context, accountNumber string) (*Account, error) {
	return m.getAccountByNumberFn(ctx, accountNumber)
}

func (m *mockStore) UpdateAccount(ctx context.Context, accountNumber string, req *UpdateBankAccountRequest) (*Account, error) {
	return m.updateAccountFn(ctx, accountNumber, req)
}

func (m *mockStore) DeleteAccount(ctx context.Context, accountNumber string) error {
	return m.deleteAccountFn(ctx, accountNumber)
}

func (m *mockStore) CreateTransaction(ctx context.Context, userID, accountNumber string, req *CreateTransactionRequest) (*Transaction, error) {
	return m.createTransactionFn(ctx, userID, accountNumber, req)
}

func (m *mockStore) GetTransactionsByAccountNumber(ctx context.Context, accountNumber string) ([]Transaction, error) {
	return m.getTransactionsByAccountNumberFn(ctx, accountNumber)
}

func (m *mockStore) GetTransactionByID(ctx context.Context, transactionID string) (*Transaction, error) {
	return m.getTransactionByIDFn(ctx, transactionID)
}

func newMockStore() *mockStore {
	m := &mockStore{}
	m.createUserFn = func(ctx context.Context, user *User, hash string) (*User, error) { return testUser("usr-new"), nil }
	m.getUserByIDFn = func(ctx context.Context, userID string) (*User, error) { return nil, errors.New("not found") }
	m.getUserByEmailFn = func(ctx context.Context, email string) (*User, error) { return nil, errors.New("not found") }
	m.updateUserFn = func(ctx context.Context, userID string, req *UpdateUserRequest) (*User, error) { return nil, errors.New("not found") }
	m.deleteUserFn = func(ctx context.Context, userID string) error { return errors.New("not found") }
	m.createAccountFn = func(ctx context.Context, userID string, req *CreateBankAccountRequest) (*Account, error) { return testAccount("01000000", userID), nil }
	m.getAccountsByUserIDFn = func(ctx context.Context, userID string) ([]Account, error) { return nil, nil }
	m.getAccountByNumberFn = func(ctx context.Context, accountNumber string) (*Account, error) { return nil, errors.New("not found") }
	m.updateAccountFn = func(ctx context.Context, accountNumber string, req *UpdateBankAccountRequest) (*Account, error) { return nil, errors.New("not found") }
	m.deleteAccountFn = func(ctx context.Context, accountNumber string) error { return errors.New("not found") }
	m.createTransactionFn = func(ctx context.Context, userID, accountNumber string, req *CreateTransactionRequest) (*Transaction, error) { return nil, errors.New("not found") }
	m.getTransactionsByAccountNumberFn = func(ctx context.Context, accountNumber string) ([]Transaction, error) { return nil, nil }
	m.getTransactionByIDFn = func(ctx context.Context, transactionID string) (*Transaction, error) { return nil, errors.New("not found") }
	return m
}

func testUser(id string) *User {
	return &User{
		ID:               id,
		Name:             "Test User",
		Address:          Address{Line1: "1 Test St", Town: "Testville", County: "Testshire", Postcode: "T1 1TT"},
		PhoneNumber:      "+44123456789",
		Email:            "test@example.com",
		CreatedTimestamp: time.Now(),
		UpdatedTimestamp: time.Now(),
	}
}

func testAccount(number, userID string) *Account {
	return &Account{
		AccountNumber:    number,
		UserID:           userID,
		SortCode:         "10-10-10",
		Name:             "Test Account",
		AccountType:      "personal",
		Balance:          100.00,
		Currency:         "GBP",
		CreatedTimestamp: time.Now(),
		UpdatedTimestamp: time.Now(),
	}
}

func testTransaction(id, accountNumber, userID string) *Transaction {
	return &Transaction{
		ID:               id,
		AccountNumber:    accountNumber,
		UserID:           userID,
		Amount:           50.00,
		Currency:         "GBP",
		Type:             "deposit",
		CreatedTimestamp: time.Now(),
	}
}

var errStore = errors.New("store error")
