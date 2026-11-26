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
		{name: "digits_and_marks", username: "bob-2_x"},
		{name: "too_short", username: "a", wantCode: CodeInvalidUsername},
		{name: "email", username: "alice@example.com", wantCode: CodeInvalidUsername},
		{name: "slash", username: "alice/bob", wantCode: CodeInvalidUsername},
		{name: "dot", username: "alice.b", wantCode: CodeInvalidUsername},
		{name: "uppercase", username: "Alice", wantCode: CodeInvalidUsername},
		{name: "too_long", username: strings.Repeat("a", 33), wantCode: CodeInvalidUsername},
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

func TestValidatePassword(t *testing.T) {
	if err := ValidatePassword("short"); problem.CodeOf(err) != CodeWeakPassword {
		t.Errorf("ValidatePassword(short) = %v, want %s", err, CodeWeakPassword)
	}
	if err := ValidatePassword("long enough"); err != nil {
		t.Errorf("ValidatePassword(long enough) = %v, want nil", err)
	}
}
