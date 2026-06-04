package internal

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SQL Queries
const (
	createUserQuery = `
		INSERT INTO users (id, name, line1, line2, line3, town, county, postcode, phone_number, email, password_hash, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`

	getUserByIDQuery = `
		SELECT id, name, line1, line2, line3, town, county, postcode, phone_number, email, password_hash, created_at, updated_at
		FROM users WHERE id = $1 AND deleted = FALSE
	`

	getUserByEmailQuery = `
		SELECT id, name, line1, line2, line3, town, county, postcode, phone_number, email, password_hash, created_at, updated_at
		FROM users WHERE email = $1 AND deleted = FALSE
	`

	updateUserQuery = `
		UPDATE users SET
			name = $2, line1 = $3, line2 = $4, line3 = $5, town = $6, county = $7, postcode = $8,
			phone_number = $9, email = $10, updated_at = $11
		WHERE id = $1
	`

	checkUserAccountsQuery = `
		SELECT COUNT(*) FROM accounts WHERE user_id = $1 AND deleted = FALSE
	`

	deleteUserQuery = `
		UPDATE users SET deleted = TRUE WHERE id = $1 AND deleted = FALSE
	`

	createAccountQuery = `
		INSERT INTO accounts (account_number, user_id, sort_code, name, account_type, balance, currency, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	getAccountsByUserIDQuery = `
		SELECT account_number, sort_code, name, account_type, balance, currency, created_at, updated_at
		FROM accounts WHERE user_id = $1 AND deleted = FALSE
		ORDER BY created_at DESC
	`

	getAccountByNumberQuery = `
		SELECT account_number, user_id, sort_code, name, account_type, balance, currency, created_at, updated_at
		FROM accounts WHERE account_number = $1 AND deleted = FALSE
	`

	updateAccountQuery = `
		UPDATE accounts SET name = $2, account_type = $3, updated_at = $4
		WHERE account_number = $1
	`

	deleteAccountQuery = `
		UPDATE accounts SET deleted = TRUE WHERE account_number = $1 AND deleted = FALSE
	`

	updateAccountBalanceQuery = `
		UPDATE accounts SET balance = $2, updated_at = $3 WHERE account_number = $1
	`

	insertTransactionQuery = `
		INSERT INTO transactions (id, account_number, user_id, amount, currency, type, reference, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	getTransactionsByAccountNumberQuery = `
		SELECT id, account_number, user_id, amount, currency, type, reference, created_at
		FROM transactions WHERE account_number = $1
		ORDER BY created_at DESC
	`

	getTransactionByIDQuery = `
		SELECT id, account_number, user_id, amount, currency, type, reference, created_at
		FROM transactions WHERE id = $1
	`
)

type DB struct {
	pool *pgxpool.Pool
}

func NewDB(ctx context.Context, connString string) (*DB, error) {
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("parsing db config: %w", err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("connecting to database: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("pinging database: %w", err)
	}

	return &DB{pool: pool}, nil
}

func (db *DB) Close() {
	db.pool.Close()
}

func (db *DB) CreateUser(ctx context.Context, user *User, passwordHash string) (*User, error) {
	user.ID = generateUserID()
	user.CreatedTimestamp = now()
	user.UpdatedTimestamp = now()
	user.PasswordHash = passwordHash

	_, err := db.pool.Exec(ctx, createUserQuery,
		user.ID, user.Name, user.Address.Line1, user.Address.Line2, user.Address.Line3,
		user.Address.Town, user.Address.County, user.Address.Postcode,
		user.PhoneNumber, user.Email, user.PasswordHash, user.CreatedTimestamp, user.UpdatedTimestamp)
	if err != nil {
		return nil, fmt.Errorf("inserting user: %w", err)
	}
	return user, nil
}

func (db *DB) GetUserByID(ctx context.Context, userID string) (*User, error) {
	var user User
	var line1, line2, line3, town, county, postcode string
	var createdAt, updatedAt time.Time

	err := db.pool.QueryRow(ctx, getUserByIDQuery, userID).Scan(
		&user.ID, &user.Name, &line1, &line2, &line3, &town, &county, &postcode,
		&user.PhoneNumber, &user.Email, &user.PasswordHash, &createdAt, &updatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("querying user: %w", err)
	}

	user.Address = Address{Line1: line1, Line2: line2, Line3: line3, Town: town, County: county, Postcode: postcode}
	user.CreatedTimestamp = createdAt
	user.UpdatedTimestamp = updatedAt
	return &user, nil
}

func (db *DB) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	var line1, line2, line3, town, county, postcode string
	var createdAt, updatedAt time.Time

	err := db.pool.QueryRow(ctx, getUserByEmailQuery, email).Scan(
		&user.ID, &user.Name, &line1, &line2, &line3, &town, &county, &postcode,
		&user.PhoneNumber, &user.Email, &user.PasswordHash, &createdAt, &updatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("querying user by email: %w", err)
	}

	user.Address = Address{Line1: line1, Line2: line2, Line3: line3, Town: town, County: county, Postcode: postcode}
	user.CreatedTimestamp = createdAt
	user.UpdatedTimestamp = updatedAt
	return &user, nil
}

func (db *DB) UpdateUser(ctx context.Context, userID string, req *UpdateUserRequest) (*User, error) {
	existing, err := db.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if req.Name != nil && *req.Name != "" {
		existing.Name = *req.Name
	}
	if req.Address != nil {
		if req.Address.Line1 != "" {
			existing.Address.Line1 = req.Address.Line1
		}
		if req.Address.Line2 != "" {
			existing.Address.Line2 = req.Address.Line2
		}
		if req.Address.Line3 != "" {
			existing.Address.Line3 = req.Address.Line3
		}
		if req.Address.Town != "" {
			existing.Address.Town = req.Address.Town
		}
		if req.Address.County != "" {
			existing.Address.County = req.Address.County
		}
		if req.Address.Postcode != "" {
			existing.Address.Postcode = req.Address.Postcode
		}
	}
	if req.PhoneNumber != nil && *req.PhoneNumber != "" {
		existing.PhoneNumber = *req.PhoneNumber
	}
	if req.Email != nil && *req.Email != "" {
		existing.Email = *req.Email
	}
	existing.UpdatedTimestamp = now()

	_, err = db.pool.Exec(ctx, updateUserQuery,
		userID, existing.Name, existing.Address.Line1, existing.Address.Line2, existing.Address.Line3,
		existing.Address.Town, existing.Address.County, existing.Address.Postcode,
		existing.PhoneNumber, existing.Email, existing.UpdatedTimestamp)
	if err != nil {
		return nil, fmt.Errorf("updating user: %w", err)
	}
	return existing, nil
}

func (db *DB) DeleteUser(ctx context.Context, userID string) error {
	// Check if user has accounts
	var count int
	err := db.pool.QueryRow(ctx, checkUserAccountsQuery, userID).Scan(&count)
	if err != nil {
		return fmt.Errorf("checking accounts: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("user has associated accounts")
	}

	tag, err := db.pool.Exec(ctx, deleteUserQuery, userID)
	if err != nil {
		return fmt.Errorf("deleting user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}
	return nil
}

func (db *DB) CreateAccount(ctx context.Context, userID string, req *CreateBankAccountRequest) (*Account, error) {
	account := &Account{
		AccountNumber:    generateAccountNumber(),
		UserID:           userID,
		SortCode:         "10-10-10",
		Name:             req.Name,
		AccountType:      req.AccountType,
		Balance:          0.00,
		Currency:         "GBP",
		CreatedTimestamp: now(),
		UpdatedTimestamp: now(),
	}

	// Keep generating if collision (very unlikely but safe)
	for {
		_, err := db.pool.Exec(ctx, createAccountQuery,
			account.AccountNumber, account.UserID, account.SortCode, account.Name, account.AccountType,
			account.Balance, account.Currency, account.CreatedTimestamp, account.UpdatedTimestamp)
		if err == nil {
			break
		}
		// If unique violation, regenerate
		if strings.Contains(err.Error(), "unique_violation") {
			account.AccountNumber = generateAccountNumber()
			continue
		}
		return nil, fmt.Errorf("inserting account: %w", err)
	}

	return account, nil
}

func (db *DB) GetAccountsByUserID(ctx context.Context, userID string) ([]Account, error) {
	rows, err := db.pool.Query(ctx, getAccountsByUserIDQuery, userID)
	if err != nil {
		return nil, fmt.Errorf("querying accounts: %w", err)
	}
	defer rows.Close()

	var accounts []Account
	for rows.Next() {
		var acc Account
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&acc.AccountNumber, &acc.SortCode, &acc.Name, &acc.AccountType,
			&acc.Balance, &acc.Currency, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scanning account: %w", err)
		}
		acc.CreatedTimestamp = createdAt
		acc.UpdatedTimestamp = updatedAt
		accounts = append(accounts, acc)
	}
	return accounts, rows.Err()
}

func (db *DB) GetAccountByNumber(ctx context.Context, accountNumber string) (*Account, error) {
	var acc Account
	var createdAt, updatedAt time.Time

	err := db.pool.QueryRow(ctx, getAccountByNumberQuery, accountNumber).Scan(
		&acc.AccountNumber, &acc.UserID, &acc.SortCode, &acc.Name, &acc.AccountType,
		&acc.Balance, &acc.Currency, &createdAt, &updatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("account not found")
	}
	if err != nil {
		return nil, fmt.Errorf("querying account: %w", err)
	}
	acc.CreatedTimestamp = createdAt
	acc.UpdatedTimestamp = updatedAt
	return &acc, nil
}

func (db *DB) UpdateAccount(ctx context.Context, accountNumber string, req *UpdateBankAccountRequest) (*Account, error) {
	existing, err := db.GetAccountByNumber(ctx, accountNumber)
	if err != nil {
		return nil, err
	}

	if req.Name != nil && *req.Name != "" {
		existing.Name = *req.Name
	}
	if req.AccountType != nil && *req.AccountType != "" {
		existing.AccountType = *req.AccountType
	}
	existing.UpdatedTimestamp = now()

	_, err = db.pool.Exec(ctx, updateAccountQuery,
		accountNumber, existing.Name, existing.AccountType, existing.UpdatedTimestamp)
	if err != nil {
		return nil, fmt.Errorf("updating account: %w", err)
	}
	return existing, nil
}

func (db *DB) DeleteAccount(ctx context.Context, accountNumber string) error {
	tag, err := db.pool.Exec(ctx, deleteAccountQuery, accountNumber)
	if err != nil {
		return fmt.Errorf("deleting account: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("account not found")
	}
	return nil
}

func (db *DB) CreateTransaction(ctx context.Context, userID, accountNumber string, req *CreateTransactionRequest) (*Transaction, error) {
	account, err := db.GetAccountByNumber(ctx, accountNumber)
	if err != nil {
		return nil, err
	}

	if account.UserID != userID {
		return nil, fmt.Errorf("forbidden: account does not belong to user")
	}

	if req.Currency != account.Currency {
		return nil, fmt.Errorf("currency mismatch")
	}

	if req.Type == "withdrawal" && account.Balance < req.Amount {
		return nil, fmt.Errorf("insufficient funds")
	}

	transaction := &Transaction{
		ID:               generateTransactionID(),
		AccountNumber:    accountNumber,
		UserID:           userID,
		Amount:           req.Amount,
		Currency:         req.Currency,
		Type:             req.Type,
		Reference:        req.Reference,
		CreatedTimestamp: now(),
	}

	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Update balance
	var newBalance float64
	if req.Type == "deposit" {
		newBalance = account.Balance + req.Amount
	} else {
		newBalance = account.Balance - req.Amount
	}

	_, err = tx.Exec(ctx, updateAccountBalanceQuery, accountNumber, newBalance, now())
	if err != nil {
		return nil, fmt.Errorf("updating balance: %w", err)
	}

	_, err = tx.Exec(ctx, insertTransactionQuery,
		transaction.ID, transaction.AccountNumber, transaction.UserID, transaction.Amount,
		transaction.Currency, transaction.Type, transaction.Reference, transaction.CreatedTimestamp)
	if err != nil {
		return nil, fmt.Errorf("inserting transaction: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing transaction: %w", err)
	}

	return transaction, nil
}

func (db *DB) GetTransactionsByAccountNumber(ctx context.Context, accountNumber string) ([]Transaction, error) {
	rows, err := db.pool.Query(ctx, getTransactionsByAccountNumberQuery, accountNumber)
	if err != nil {
		return nil, fmt.Errorf("querying transactions: %w", err)
	}
	defer rows.Close()

	var transactions []Transaction
	for rows.Next() {
		var t Transaction
		var createdAt time.Time
		if err := rows.Scan(&t.ID, &t.AccountNumber, &t.UserID, &t.Amount, &t.Currency, &t.Type, &t.Reference, &createdAt); err != nil {
			return nil, fmt.Errorf("scanning transaction: %w", err)
		}
		t.CreatedTimestamp = createdAt
		transactions = append(transactions, t)
	}
	return transactions, rows.Err()
}

func (db *DB) GetTransactionByID(ctx context.Context, transactionID string) (*Transaction, error) {
	var t Transaction
	var createdAt time.Time

	err := db.pool.QueryRow(ctx, getTransactionByIDQuery, transactionID).Scan(
		&t.ID, &t.AccountNumber, &t.UserID, &t.Amount, &t.Currency, &t.Type, &t.Reference, &createdAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("transaction not found")
	}
	if err != nil {
		return nil, fmt.Errorf("querying transaction: %w", err)
	}
	t.CreatedTimestamp = createdAt
	return &t, nil
}
