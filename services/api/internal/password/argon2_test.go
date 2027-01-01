package password

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestHashProducesArgon2idPHCString(t *testing.T) {
	hash, err := Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("Hash returned error: %v", err)
	}

	prefix := "$argon2id$v=19$m=65536,t=3,p=4$"
	if !strings.HasPrefix(hash, prefix) {
		t.Fatalf("unexpected hash prefix: %q", hash)
	}

	parts := strings.Split(strings.TrimPrefix(hash, prefix), "$")
	if len(parts) != 2 {
		t.Fatalf("expected salt and hash sections, got %q", hash)
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[0])
	if err != nil {
		t.Fatalf("invalid salt encoding: %v", err)
	}
	if len(salt) != saltLength {
		t.Fatalf("expected salt length %d, got %d", saltLength, len(salt))
	}

	key, err := base64.RawStdEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("invalid key encoding: %v", err)
	}
	if len(key) != keyLength {
		t.Fatalf("expected key length %d, got %d", keyLength, len(key))
	}

	again, err := Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("second Hash returned error: %v", err)
	}
	if again == hash {
		t.Fatal("expected different salts to produce different hashes")
	}
}
