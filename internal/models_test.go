package internal

import (
	"testing"
)

func TestValidUserID(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want bool
	}{
		{"valid", "usr-abc123", true},
		{"valid with numbers", "usr-ABC123", true},
		{"missing prefix", "abc123", false},
		{"empty", "", false},
		{"just prefix", "usr-", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidUserID(tt.id); got != tt.want {
				t.Errorf("ValidUserID(%q) = %v, want %v", tt.id, got, tt.want)
			}
		})
	}
}

func TestValidAccountNumber(t *testing.T) {
	tests := []struct {
		name string
		num  string
		want bool
	}{
		{"valid", "01234567", true},
		{"valid 2", "01987654", true},
		{"missing prefix", "12345678", false},
		{"too short", "01", false},
		{"too long", "012345678", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidAccountNumber(tt.num); got != tt.want {
				t.Errorf("ValidAccountNumber(%q) = %v, want %v", tt.num, got, tt.want)
			}
		})
	}
}

func TestValidTransactionID(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want bool
	}{
		{"valid", "tan-123abc", true},
		{"valid uppercase", "tan-ABC123", true},
		{"missing prefix", "123abc", false},
		{"too short", "tan-", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidTransactionID(tt.id); got != tt.want {
				t.Errorf("ValidTransactionID(%q) = %v, want %v", tt.id, got, tt.want)
			}
		})
	}
}

func TestValidEmail(t *testing.T) {
	tests := []struct {
		email string
		want  bool
	}{
		{"test@example.com", true},
		{"user.name+tag@example.co.uk", true},
		{"invalid", false},
		{"@example.com", false},
		{"test@", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(tt.email, func(t *testing.T) {
			if got := ValidEmail(tt.email); got != tt.want {
				t.Errorf("ValidEmail(%q) = %v, want %v", tt.email, got, tt.want)
			}
		})
	}
}

func TestValidPhoneNumber(t *testing.T) {
	tests := []struct {
		phone string
		want  bool
	}{
		{"+44123456789", true},
		{"+11234567890", true},
		{"+123456789012345", true},
		{"0123456789", false},
		{"+0123456789", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(tt.phone, func(t *testing.T) {
			if got := ValidPhoneNumber(tt.phone); got != tt.want {
				t.Errorf("ValidPhoneNumber(%q) = %v, want %v", tt.phone, got, tt.want)
			}
		})
	}
}

func TestGenerateUserID(t *testing.T) {
	id := generateUserID()
	if !ValidUserID(id) {
		t.Errorf("generateUserID() = %q, not valid", id)
	}
}

func TestGenerateAccountNumber(t *testing.T) {
	num := generateAccountNumber()
	if !ValidAccountNumber(num) {
		t.Errorf("generateAccountNumber() = %q, not valid", num)
	}
}

func TestGenerateTransactionID(t *testing.T) {
	id := generateTransactionID()
	if !ValidTransactionID(id) {
		t.Errorf("generateTransactionID() = %q, not valid", id)
	}
}
