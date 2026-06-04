package internal

import (
	"context"
)

// Store defines the interface for database operations.
// This abstraction allows handlers to be unit tested with a mock implementation.
type Store interface {
	CreateUser(ctx context.Context, user *User, passwordHash string) (*User, error)
	GetUserByID(ctx context.Context, userID string) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	UpdateUser(ctx context.Context, userID string, req *UpdateUserRequest) (*User, error)
	DeleteUser(ctx context.Context, userID string) error

	CreateAccount(ctx context.Context, userID string, req *CreateBankAccountRequest) (*Account, error)
	GetAccountsByUserID(ctx context.Context, userID string) ([]Account, error)
	GetAccountByNumber(ctx context.Context, accountNumber string) (*Account, error)
	UpdateAccount(ctx context.Context, accountNumber string, req *UpdateBankAccountRequest) (*Account, error)
	DeleteAccount(ctx context.Context, accountNumber string) error

	CreateTransaction(ctx context.Context, userID, accountNumber string, req *CreateTransactionRequest) (*Transaction, error)
	GetTransactionsByAccountNumber(ctx context.Context, accountNumber string) ([]Transaction, error)
	GetTransactionByID(ctx context.Context, transactionID string) (*Transaction, error)
}
