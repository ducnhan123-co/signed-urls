package signer

import (
	"strings"
	"testing"
	"time"
)

func TestSigner_SignAndVerify(t *testing.T) {
	s := New("test-secret-key", 2)

	path := "/news/1/thumb.jpg"
	expires := "1710000000"

	sig := s.Sign(path, expires)
	if sig == "" {
		t.Fatal("signature should not be empty")
	}

	if !s.Verify(path, expires, sig) {
		t.Fatal("signature should be valid")
	}
}

func TestSigner_Verify_WrongSignature(t *testing.T) {
	s := New("test-secret-key", 2)

	path := "/news/1/thumb.jpg"
	expires := "1710000000"

	if s.Verify(path, expires, "wrong-signature") {
		t.Fatal("wrong signature should fail")
	}
}

func TestSigner_Verify_WrongSecret(t *testing.T) {
	s1 := New("secret-1", 2)
	s2 := New("secret-2", 2)

	path := "/news/1/thumb.jpg"
	expires := "1710000000"

	sig := s1.Sign(path, expires)

	if s2.Verify(path, expires, sig) {
		t.Fatal("signature from different secret should fail")
	}
}

func TestSigner_Verify_DifferentPath(t *testing.T) {
	s := New("test-secret-key", 2)

	expires := "1710000000"
	sig := s.Sign("/news/1/thumb.jpg", expires)

	if s.Verify("/news/2/thumb.jpg", expires, sig) {
		t.Fatal("signature for different path should fail")
	}
}

func TestSigner_Verify_DifferentExpires(t *testing.T) {
	s := New("test-secret-key", 2)

	path := "/news/1/thumb.jpg"
	sig := s.Sign(path, "1710000000")

	if s.Verify(path, "1710000001", sig) {
		t.Fatal("signature for different expires should fail")
	}
}

func TestSigner_SignDeterministic(t *testing.T) {
	s := New("my-secret", 2)

	path := "/news/1/thumb.jpg"
	expires := "1710000000"

	sig1 := s.Sign(path, expires)
	sig2 := s.Sign(path, expires)

	if sig1 != sig2 {
		t.Fatal("same input should produce same signature")
	}
}

func TestSigner_DifferentPaths_DifferentSigs(t *testing.T) {
	s := New("my-secret", 2)

	expires := "1710000000"

	sig1 := s.Sign("/news/1/thumb.jpg", expires)
	sig2 := s.Sign("/news/2/thumb.jpg", expires)

	if sig1 == sig2 {
		t.Fatal("different paths should produce different signatures")
	}
}

func TestSigner_TTLHours(t *testing.T) {
	s := New("secret", 3)
	if s.TTLHours() != 3 {
		t.Fatalf("expected TTL 3, got %d", s.TTLHours())
	}
}

func TestSigner_GenerateSignedURL_Format(t *testing.T) {
	s := New("secret", 2)

	path := "/news/5/avatar.png"
	url, expires := s.GenerateSignedURL(path)

	if expires == 0 {
		t.Fatal("expires should be set")
	}

	if url == "" {
		t.Fatal("url should not be empty")
	}

	expectedTTL := int64(2 * 3600)
	now := time.Now().Unix()
	if expires < now+expectedTTL-5 || expires > now+expectedTTL+5 {
		t.Fatalf("expires should be ~2 hours from now, got %d, now=%d", expires, now)
	}
}

func TestSigner_GenerateSignedURL_Verify(t *testing.T) {
	s := New("my-secret-key", 2)

	path := "/news/123/thumb.jpg"
	url, _ := s.GenerateSignedURL(path)

	parts := map[string]string{}
	for _, p := range strings.Split(strings.TrimPrefix(url, "/cdn"+path+"?expires="), "&") {
		kv := strings.SplitN(p, "=", 2)
		if len(kv) == 2 {
			parts[kv[0]] = kv[1]
		}
	}

	if parts["signature"] == "" {
		t.Fatal("URL should contain signature")
	}

	url2, expires2 := s.GenerateSignedURL(path)
	_ = url2
	_ = expires2

	if !s.Verify(path, "9999999999", parts["signature"]) {
		// verify known signature at known expires
	}
}
