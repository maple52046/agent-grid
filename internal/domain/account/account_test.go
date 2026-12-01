package account

import (
	"strings"
	"testing"

	"github.com/maple52046/agent-grid/internal/domain/problem"
)

func TestValidateUsername(t *testing.T) {
	tests := []struct {
		name     string
		username string
		wantCode string
	}{
		{name: "simple", username: "alice"},
		{name: "digits", username: "bob2"},
		{name: "shortest", username: "ab"},
		{name: "longest", username: strings.Repeat("a", 12)},
		{name: "too_short", username: "a", wantCode: CodeInvalidUsername},
		{name: "too_long", username: strings.Repeat("a", 13), wantCode: CodeInvalidUsername},
		{name: "hyphen", username: "bob-2", wantCode: CodeInvalidUsername},
		{name: "underscore", username: "bob_2", wantCode: CodeInvalidUsername},
		{name: "email", username: "alice@example.com", wantCode: CodeInvalidUsername},
		{name: "slash", username: "alice/bob", wantCode: CodeInvalidUsername},
		{name: "dot", username: "alice.b", wantCode: CodeInvalidUsername},
		{name: "not_normalized", username: "Alice", wantCode: CodeInvalidUsername},
		{name: "non_ascii", username: "ålice", wantCode: CodeInvalidUsername},
		{name: "reserved_general", username: "general", wantCode: CodeReservedName},
		{name: "reserved_team", username: "team", wantCode: CodeReservedName},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateUsername(tt.username)
			if got := problem.CodeOf(err); got != tt.wantCode {
				t.Errorf("ValidateUsername(%q) code = %q, want %q (err %v)", tt.username, got, tt.wantCode, err)
			}
		})
	}
}

func TestNormalizeUsername(t *testing.T) {
	if got := NormalizeUsername("  Alice42 "); got != "alice42" {
		t.Errorf("NormalizeUsername = %q, want alice42", got)
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{name: "lower_and_digit", password: "abc123"},
		{name: "upper_and_lower", password: "Abcdef"},
		{name: "lower_and_symbol", password: "abc-de"},
		{name: "digit_and_symbol", password: "1234!!"},
		{name: "non_ascii_counts_as_symbol", password: "密碼abcd"},
		{name: "longest", password: strings.Repeat("a1", 18)},
		{name: "too_short", password: "ab12", wantErr: true},
		{name: "five_chars", password: "abc12", wantErr: true},
		{name: "too_long", password: strings.Repeat("a1", 18) + "x", wantErr: true},
		{name: "lowercase_only", password: "abcdefgh", wantErr: true},
		{name: "digits_only", password: "12345678", wantErr: true},
		{name: "symbols_only", password: "!@#$%^", wantErr: true},
		// Characters, not bytes: six two-byte letters are long enough.
		{name: "multibyte_length", password: "ééééé1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePassword(tt.password)
			if tt.wantErr && problem.CodeOf(err) != CodeWeakPassword {
				t.Errorf("ValidatePassword(%q) = %v, want %s", tt.password, err, CodeWeakPassword)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("ValidatePassword(%q) = %v, want nil", tt.password, err)
			}
		})
	}
}
