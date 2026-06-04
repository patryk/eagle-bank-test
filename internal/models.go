package internal

import (
	"math/rand/v2"
	"regexp"
	"strings"
	"time"
)

type Address struct {
	Line1    string `json:"line1"`
	Line2    string `json:"line2,omitempty"`
	Line3    string `json:"line3,omitempty"`
	Town     string `json:"town"`
	County   string `json:"county"`
	Postcode string `json:"postcode"`
}

type User struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	Address          Address   `json:"address"`
	PhoneNumber      string    `json:"phoneNumber"`
	Email            string    `json:"email"`
	PasswordHash     string    `json:"-"`
	CreatedTimestamp time.Time `json:"createdTimestamp"`
	UpdatedTimestamp time.Time `json:"updatedTimestamp"`
}

type Account struct {
	AccountNumber    string    `json:"accountNumber"`
	UserID           string    `json:"-"`
	SortCode         string    `json:"sortCode"`
	Name             string    `json:"name"`
	AccountType      string    `json:"accountType"`
	Balance          float64   `json:"balance"`
	Currency         string    `json:"currency"`
	CreatedTimestamp time.Time `json:"createdTimestamp"`
	UpdatedTimestamp time.Time `json:"updatedTimestamp"`
}

type Transaction struct {
	ID               string    `json:"id"`
	AccountNumber    string    `json:"-"`
	UserID           string    `json:"userId"`
	Amount           float64   `json:"amount"`
	Currency         string    `json:"currency"`
	Type             string    `json:"type"`
	Reference        string    `json:"reference,omitempty"`
	CreatedTimestamp time.Time `json:"createdTimestamp"`
}

// Request/Response structs
type CreateUserRequest struct {
	Name        string  `json:"name"`
	Address     Address `json:"address"`
	PhoneNumber string  `json:"phoneNumber"`
	Email       string  `json:"email"`
	Password    string  `json:"password"`
}

type UpdateUserRequest struct {
	Name        *string  `json:"name,omitempty"`
	Address     *Address `json:"address,omitempty"`
	PhoneNumber *string  `json:"phoneNumber,omitempty"`
	Email       *string  `json:"email,omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type CreateBankAccountRequest struct {
	Name        string `json:"name"`
	AccountType string `json:"accountType"`
}

type UpdateBankAccountRequest struct {
	Name        *string `json:"name,omitempty"`
	AccountType *string `json:"accountType,omitempty"`
}

type CreateTransactionRequest struct {
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	Type      string  `json:"type"`
	Reference string  `json:"reference,omitempty"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}

type BadRequestErrorResponse struct {
	Message string      `json:"message"`
	Details []FieldError `json:"details"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

type ListBankAccountsResponse struct {
	Accounts []Account `json:"accounts"`
}

type ListTransactionsResponse struct {
	Transactions []Transaction `json:"transactions"`
}

// Validation helpers
var (
	userIDRegex       = regexp.MustCompile(`^usr-[A-Za-z0-9]+$`)
	accountNumberRegex = regexp.MustCompile(`^01\d{6}$`)
	transactionIDRegex = regexp.MustCompile(`^tan-[A-Za-z0-9]+$`)
	phoneNumberRegex  = regexp.MustCompile(`^\+[1-9]\d{1,14}$`)
	emailRegex        = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
)

func generateUserID() string {
	return "usr-" + randomAlphanumeric(12)
}

func generateAccountNumber() string {
	var sb strings.Builder
	sb.WriteString("01")
	for i := 0; i < 6; i++ {
		sb.WriteByte(byte('0' + rand.IntN(10)))
	}
	return sb.String()
}

func generateTransactionID() string {
	return "tan-" + randomAlphanumeric(12)
}

func randomAlphanumeric(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.IntN(len(charset))]
	}
	return string(b)
}

func ValidUserID(id string) bool {
	return userIDRegex.MatchString(id)
}

func ValidAccountNumber(acc string) bool {
	return accountNumberRegex.MatchString(acc)
}

func ValidTransactionID(id string) bool {
	return transactionIDRegex.MatchString(id)
}

func ValidEmail(email string) bool {
	return emailRegex.MatchString(email)
}

func ValidPhoneNumber(phone string) bool {
	return phoneNumberRegex.MatchString(phone)
}

func now() time.Time {
	return time.Now().UTC().Truncate(time.Second)
}

func NewBadRequestError(field, message string) BadRequestErrorResponse {
	return BadRequestErrorResponse{
		Message: "Validation failed",
		Details: []FieldError{
			{
				Field:   field,
				Message: message,
				Type:    "required",
			},
		},
	}
}

func WrapBadRequestErrors(details []FieldError) BadRequestErrorResponse {
	return BadRequestErrorResponse{
		Message: "Validation failed",
		Details: details,
	}
}
