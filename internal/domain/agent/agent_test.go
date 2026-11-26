package agent

import (
	"testing"
	"time"
)

func TestParseRef(t *testing.T) {
	tests := []struct {
		in      string
		want    Ref
		wantErr bool
	}{
		{in: "ag_123", want: Ref{ID: "ag_123"}},
		{in: "bob/codex", want: Ref{Username: "bob", Name: "codex"}},
		{in: " bob/codex ", want: Ref{Username: "bob", Name: "codex"}},
		{in: "", wantErr: true},
		{in: "/codex", wantErr: true},
		{in: "bob/", wantErr: true},
		{in: "a/b/c", wantErr: true},
	}
	for _, tt := range tests {
		got, err := ParseRef(tt.in)
		if (err != nil) != tt.wantErr {
			t.Errorf("ParseRef(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseRef(%q) = %+v, want %+v", tt.in, got, tt.want)
		}
	}
}

func TestValidateName(t *testing.T) {
	for _, ok := range []string{"codex", "bob-2", "a"} {
		if err := ValidateName(ok); err != nil {
			t.Errorf("ValidateName(%q) = %v, want nil", ok, err)
		}
	}
	for _, bad := range []string{"", "-x", "Codex", "a_b", "a/b"} {
		if err := ValidateName(bad); err == nil {
			t.Errorf("ValidateName(%q) = nil, want error", bad)
		}
	}
}

func TestOnline(t *testing.T) {
	now := time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		seen time.Time
		want bool
	}{
		{name: "never", seen: time.Time{}, want: false},
		{name: "recent", seen: now.Add(-10 * time.Second), want: true},
		{name: "at_threshold", seen: now.Add(-45 * time.Second), want: false},
	}
	for _, tt := range tests {
		if got := Online(tt.seen, now, 45*time.Second); got != tt.want {
			t.Errorf("Online(%s) = %v, want %v", tt.name, got, tt.want)
		}
	}
}
