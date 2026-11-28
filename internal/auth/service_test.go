package auth

import (
	"testing"

	appdb "nervum-desktop/internal/db"
)

func TestRegisterThenLoginThenMe(t *testing.T) {
	dir := t.TempDir()
	database, err := appdb.Open(dir)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer database.Close()

	svc := NewService(database)

	user, err := svc.Register(RegisterInput{
		OrganizationName: "Acme",
		Email:            "flavio@igoove.com",
		Password:         "senha-super-secreta",
		FullName:         "Flavio",
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if user.Role != "admin" {
		t.Fatalf("expected admin role, got %s", user.Role)
	}

	if _, err := svc.Login(LoginInput{Email: "flavio@igoove.com", Password: "senha-errada"}); err == nil {
		t.Fatalf("expected login to fail with wrong password")
	}

	loggedIn, err := svc.Login(LoginInput{Email: "flavio@igoove.com", Password: "senha-super-secreta"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if loggedIn.ID != user.ID {
		t.Fatalf("logged in user id mismatch")
	}

	me, err := svc.Me()
	if err != nil {
		t.Fatalf("me: %v", err)
	}
	if me.Email != "flavio@igoove.com" {
		t.Fatalf("unexpected me: %+v", me)
	}

	if err := svc.Logout(); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, err := svc.Me(); err == nil {
		t.Fatalf("expected Me() to fail after logout")
	}
}
