package service

import (
	"testing"
	"time"

	"moneynote/internal/db"
	"moneynote/internal/model"
)

func TestMemberPINLogin(t *testing.T) {
	gdb := newTestDB(t)
	// Seed the two fixed member PINs (4862→哈基米, 1793→米基哈).
	if err := db.Seed(gdb, base); err != nil {
		t.Fatal(err)
	}
	auth := NewAuthService(gdb, "test-secret", time.Hour)

	// Each PIN logs in as its own member.
	cases := map[string]string{"4862": "哈基米", "1793": "米基哈"}
	for pin, name := range cases {
		res, err := auth.Login(pin)
		if err != nil {
			t.Fatalf("login %s: %v", pin, err)
		}
		if res.Member == nil || res.Member.Name != name {
			t.Fatalf("login %s: got member %+v want %s", pin, res.Member, name)
		}
		// The token must carry the member id so entries can be attributed.
		claims, err := auth.ParseToken(res.Token)
		if err != nil {
			t.Fatalf("parse token: %v", err)
		}
		if claims.MemberID != res.Member.ID {
			t.Fatalf("token mid=%d want %d", claims.MemberID, res.Member.ID)
		}
	}

	// A wrong PIN fails.
	if _, err := auth.Login("0000"); err != ErrInvalidPIN {
		t.Fatalf("wrong pin: want ErrInvalidPIN, got %v", err)
	}

	// Seeding is idempotent: re-running keeps exactly two credentials.
	if err := db.Seed(gdb, base); err != nil {
		t.Fatal(err)
	}
	var n int64
	gdb.Model(&model.MemberCredential{}).Count(&n)
	if n != 2 {
		t.Fatalf("credential count=%d want 2", n)
	}
}

func TestSetupRejectedWhenAlreadyConfigured(t *testing.T) {
	gdb := newTestDB(t)
	// Seeding always installs member credentials, so the system is already
	// usable and the public setup endpoint must not mint a privileged token.
	if err := db.Seed(gdb, base); err != nil {
		t.Fatal(err)
	}
	auth := NewAuthService(gdb, "secret", time.Hour)
	if _, err := auth.Setup("9999"); err != ErrAlreadyConfigured {
		t.Fatalf("setup on configured system: want ErrAlreadyConfigured, got %v", err)
	}
	// The bogus PIN must not have been stored as a family PIN either.
	if _, err := auth.Login("9999"); err != ErrInvalidPIN {
		t.Fatalf("bogus PIN should not log in, got %v", err)
	}
}

func TestFamilyPINHasNoMember(t *testing.T) {
	gdb := newTestDB(t)
	auth := NewAuthService(gdb, "secret", time.Hour)
	// No member credentials seeded here, so Setup can establish a family PIN.
	if _, err := auth.Setup("2468"); err != nil {
		t.Fatalf("setup: %v", err)
	}
	res, err := auth.Login("2468")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if res.Member != nil {
		t.Fatalf("family login should have no member, got %+v", res.Member)
	}
	claims, _ := auth.ParseToken(res.Token)
	if claims.MemberID != 0 {
		t.Fatalf("family token mid=%d want 0", claims.MemberID)
	}
}
