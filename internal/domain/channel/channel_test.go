package channel

import (
	"testing"

	"github.com/maple52046/agent-grid/internal/domain/account"
)

func TestName(t *testing.T) {
	if got := (Channel{Slug: "general"}).Name(); got != "general" {
		t.Errorf("system channel Name() = %q, want general", got)
	}
	if got := (Channel{Namespace: "alice", Slug: "build"}).Name(); got != "alice/build" {
		t.Errorf("user channel Name() = %q, want alice/build", got)
	}
}

func TestParseName(t *testing.T) {
	tests := []struct {
		in            string
		wantNamespace string
		wantSlug      string
		wantErr       bool
	}{
		{in: "general", wantSlug: "general"},
		{in: "alice/build", wantNamespace: "alice", wantSlug: "build"},
		{in: "/build", wantErr: true},
		{in: "alice/Build", wantErr: true},
		{in: "alice/", wantErr: true},
	}
	for _, tt := range tests {
		ns, slug, err := ParseName(tt.in)
		if (err != nil) != tt.wantErr {
			t.Errorf("ParseName(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
			continue
		}
		if ns != tt.wantNamespace || slug != tt.wantSlug {
			t.Errorf("ParseName(%q) = %q, %q, want %q, %q", tt.in, ns, slug, tt.wantNamespace, tt.wantSlug)
		}
	}
}

func TestCanManage(t *testing.T) {
	alice := account.Principal{UserID: "u1", Role: account.RoleUser}
	bob := account.Principal{UserID: "u2", Role: account.RoleUser}
	admin := account.Principal{UserID: "u3", Role: account.RoleAdmin}
	owned := Channel{Namespace: "alice", Slug: "build", OwnerID: "u1"}
	system := Channel{Slug: "general", IsDefault: true}
	tests := []struct {
		name string
		p    account.Principal
		c    Channel
		want bool
	}{
		{name: "owner", p: alice, c: owned, want: true},
		{name: "other_user", p: bob, c: owned, want: false},
		{name: "admin", p: admin, c: owned, want: true},
		{name: "user_on_system", p: alice, c: system, want: false},
		{name: "admin_on_system", p: admin, c: system, want: true},
	}
	for _, tt := range tests {
		if got := CanManage(tt.p, tt.c); got != tt.want {
			t.Errorf("CanManage(%s) = %v, want %v", tt.name, got, tt.want)
		}
	}
	if !CanJoinDirectly(bob, system) {
		t.Error("CanJoinDirectly(user, default channel) = false, want true")
	}
	if CanJoinDirectly(bob, owned) {
		t.Error("CanJoinDirectly(other user, owned channel) = true, want false")
	}
}
