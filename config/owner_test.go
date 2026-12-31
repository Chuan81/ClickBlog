package config

import (
	"strings"
	"testing"

	"github.com/Chuan81/ClickBlog/models"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestEnsureOwner(t *testing.T) {
	old := verifiedOwner
	t.Cleanup(func() { verifiedOwner = old })
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct{ name, password string }{
		{"admin", ""}, {"", "password"}, {"ClickBlog", "password"}, {"admin", "short"},
		{"admin", strings.Repeat("x", 73)}, {strings.Repeat("x", 129), "password"},
	} {
		t.Setenv("OWNER_USERNAME", tc.name)
		t.Setenv("OWNER_PASSWORD", tc.password)
		if EnsureOwner(db) == nil || IsOwner(tc.name) {
			t.Fatalf("accepted invalid configuration for %q", tc.name)
		}
	}
	t.Setenv("OWNER_USERNAME", " admin ")
	t.Setenv("OWNER_PASSWORD", "original-password")
	if err := EnsureOwner(db); err != nil || !IsOwner("admin") || IsOwner("Admin") {
		t.Fatal("bootstrap", err)
	}
	var user models.User
	if err := db.First(&user).Error; err != nil || user.Password == "original-password" {
		t.Fatal("password storage", err)
	}
	t.Setenv("OWNER_PASSWORD", "another-password")
	if EnsureOwner(db) == nil || IsOwner("admin") {
		t.Fatal("granted ownership on password mismatch")
	}
	t.Setenv("OWNER_PASSWORD", "original-password")
	if err := EnsureOwner(db); err != nil || !IsOwner("admin") {
		t.Fatal("matching existing account", err)
	}
	var after models.User
	if err := db.First(&after).Error; err != nil || after.Password != user.Password {
		t.Fatal("changed existing password", err)
	}
	t.Setenv("OWNER_USERNAME", "")
	t.Setenv("OWNER_PASSWORD", "")
	if err := EnsureOwner(db); err != nil || IsOwner("admin") || IsOwner("") {
		t.Fatal("unexpected owner without configuration", err)
	}
}
