package web

import (
	"strings"
	"testing"
)

func TestPasswordValidation(t *testing.T) {
	cases := map[string]bool{
		"abc12345":               true,
		"Abcdefg1":               true,
		"12345678":               false,
		"abcdefgh":               false,
		"a1":                     false,
		strings.Repeat("a1", 17): false,
	}
	for value, valid := range cases {
		message := Password(value)
		if valid && message != "" {
			t.Fatalf("expected %q valid, got %q", value, message)
		}
		if !valid && message == "" {
			t.Fatalf("expected %q invalid", value)
		}
	}
}

func TestUsernameEmailColorCode(t *testing.T) {
	if Username("abc_123") != "" {
		t.Fatal("valid username rejected")
	}
	if Username("1abc") == "" {
		t.Fatal("invalid username accepted")
	}
	if Email("a@b.com") != "" {
		t.Fatal("valid email rejected")
	}
	if Email("a@b") == "" {
		t.Fatal("invalid email accepted")
	}
	if Color("#A1b2C3") != "" {
		t.Fatal("valid color rejected")
	}
	if Color("red") == "" {
		t.Fatal("invalid color accepted")
	}
	if Code("123456") != "" {
		t.Fatal("valid code rejected")
	}
	if Code("12345") == "" {
		t.Fatal("invalid code accepted")
	}
}
