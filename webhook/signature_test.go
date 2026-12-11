package webhook

import (
	"strings"
	"testing"
)

func TestSignAndVerify(t *testing.T) {
	secret := []byte("test-webhook-secret")
	payload := []byte(`{"Event":"delivered","QueueMsgID":42}`)

	sig := Sign(secret, payload)
	if !strings.HasPrefix(sig, "sha256=") {
		t.Fatalf("expected sha256= prefix, got %q", sig)
	}
	// "sha256=" (7) + 64 lowercase hex chars = 71.
	if len(sig) != 7+64 {
		t.Fatalf("unexpected signature length %d: %q", len(sig), sig)
	}
	// RFC 4231 Test Case 2: exact HMAC-SHA256 vector check.
	const rfc4231Want = "sha256=5bdcc146bf60754e6a042426089575c75a003f089d2739839dec58b964ec3843"
	if got := Sign([]byte("Jefe"), []byte("what do ya want for nothing?")); got != rfc4231Want {
		t.Fatalf("RFC 4231 vector mismatch: got %q, want %q", got, rfc4231Want)
	}

	if !Verify(secret, payload, sig) {
		t.Fatalf("Verify returned false for valid signature")
	}
	if Verify([]byte("wrong-secret"), payload, sig) {
		t.Fatalf("Verify returned true for wrong secret")
	}
	if Verify(secret, []byte(`{"Event":"failed","QueueMsgID":42}`), sig) {
		t.Fatalf("Verify returned true for tampered payload")
	}
	if Verify(secret, payload, strings.TrimPrefix(sig, "sha256=")) {
		t.Fatalf("Verify returned true without sha256= prefix")
	}
	if Verify(secret, payload, "sha256=not-hex") {
		t.Fatalf("Verify returned true for invalid hex")
	}
	if Verify(secret, payload, "sha256=deadbeef") {
		t.Fatalf("Verify returned true for truncated digest")
	}
	if Verify(nil, payload, sig) {
		t.Fatalf("Verify returned true for empty secret")
	}
	if got := Sign(nil, payload); got != "" {
		t.Fatalf("Sign with empty secret returned %q, want empty", got)
	}
	// Empty payload with non-empty secret should still sign and verify.
	emptySig := Sign(secret, nil)
	if !Verify(secret, nil, emptySig) {
		t.Fatalf("Verify returned false for empty payload")
	}
}

func TestSignFromEnv(t *testing.T) {
	payload := []byte(`{"Version":0,"Subject":"hello"}`)

	t.Setenv(SignatureEnvVar, "")
	if got := SignFromEnv(payload); got != "" {
		t.Fatalf("expected empty signature when %s is empty, got %q", SignatureEnvVar, got)
	}

	const envSecret = "env-secret-value"
	t.Setenv(SignatureEnvVar, envSecret)
	got := SignFromEnv(payload)
	if got == "" {
		t.Fatalf("expected non-empty signature when %s is set", SignatureEnvVar)
	}
	if !Verify([]byte(envSecret), payload, got) {
		t.Fatalf("SignFromEnv produced unverifiable signature %q", got)
	}
}
