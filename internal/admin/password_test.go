package admin

import "testing"

func TestPasswordHashAndVerify(t *testing.T) {
	encoded, err := HashPassword("correct-horse-battery-staple")
	if err != nil {
		t.Fatal(err)
	}
	valid, err := VerifyPassword(encoded, "correct-horse-battery-staple")
	if err != nil || !valid {
		t.Fatalf("valid password verification = %v, %v", valid, err)
	}
	invalid, err := VerifyPassword(encoded, "incorrect-password")
	if err != nil || invalid {
		t.Fatalf("invalid password verification = %v, %v", invalid, err)
	}
}

func TestHashPasswordRejectsShortPassword(t *testing.T) {
	if _, err := HashPassword("too-short"); err == nil {
		t.Fatal("expected short password error")
	}
}
