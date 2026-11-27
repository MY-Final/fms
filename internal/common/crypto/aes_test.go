package crypto

import (
	"strings"
	"testing"
)

func TestEncryptDecryptString(t *testing.T) {
	secret := "test-secret-key-123"
	plain := "sk-newapi-super-secret-token"

	cipherText, err := EncryptString(secret, plain)
	if err != nil {
		t.Fatalf("EncryptString failed: %v", err)
	}
	if !strings.HasPrefix(cipherText, "enc:v1:") {
		t.Fatalf("expected enc:v1: prefix, got %q", cipherText)
	}
	if cipherText == plain {
		t.Fatalf("ciphertext must not equal plaintext")
	}

	// Idempotent if already encrypted
	cipherAgain, err := EncryptString(secret, cipherText)
	if err != nil {
		t.Fatalf("EncryptString idempotent failed: %v", err)
	}
	if cipherAgain != cipherText {
		t.Fatalf("expected identical ciphertext when re-encrypting")
	}

	decrypted, err := DecryptString(secret, cipherText)
	if err != nil {
		t.Fatalf("DecryptString failed: %v", err)
	}
	if decrypted != plain {
		t.Fatalf("expected %q, got %q", plain, decrypted)
	}
}
