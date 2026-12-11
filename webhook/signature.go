package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"
)

const (
	// SignatureHeader is the HTTP header carrying the optional HMAC-SHA256 webhook signature.
	SignatureHeader = "X-Hanzo-Mail-Signature"

	// SignatureEnvVar is the environment variable holding the shared secret used
	// to sign outgoing webhook HTTP requests. When unset or empty, requests are
	// not signed.
	SignatureEnvVar = "HANZO_MAIL_WEBHOOK_SECRET"

	signaturePrefix = "sha256="
)

// Sign computes the HMAC-SHA256 signature header value ("sha256=<hex>") for
// payload using secret. It returns an empty string when secret is empty.
func Sign(secret, payload []byte) string {
	if len(secret) == 0 {
		return ""
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write(payload)
	return signaturePrefix + hex.EncodeToString(mac.Sum(nil))
}

// SignFromEnv signs payload using the secret from HANZO_MAIL_WEBHOOK_SECRET.
// It returns an empty string when the environment variable is unset or empty.
func SignFromEnv(payload []byte) string {
	secret := os.Getenv(SignatureEnvVar)
	if secret == "" {
		return ""
	}
	return Sign([]byte(secret), payload)
}

// Verify checks whether signature is a valid "sha256=<hex>" HMAC-SHA256
// signature of payload under secret using constant-time comparison.
func Verify(secret, payload []byte, signature string) bool {
	if len(secret) == 0 {
		return false
	}
	hexSig, ok := strings.CutPrefix(signature, signaturePrefix)
	if !ok {
		return false
	}
	got, err := hex.DecodeString(hexSig)
	if err != nil || len(got) != sha256.Size {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write(payload)
	return hmac.Equal(got, mac.Sum(nil))
}
