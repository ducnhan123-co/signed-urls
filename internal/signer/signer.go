package signer

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"
)

type Signer struct {
	secret      string
	urlTTLHours int
}

func New(secret string, urlTTLHours int) *Signer {
	return &Signer{
		secret:      secret,
		urlTTLHours: urlTTLHours,
	}
}

func (s *Signer) Sign(path, expires string) string {
	message := path + ":" + expires
	h := hmac.New(sha256.New, []byte(s.secret))
	h.Write([]byte(message))
	return hex.EncodeToString(h.Sum(nil))
}

func (s *Signer) Verify(path, expires, signature string) bool {
	expected := s.Sign(path, expires)
	return hmac.Equal([]byte(expected), []byte(signature))
}

func (s *Signer) GenerateSignedURL(internalPath string) (url string, expires int64) {
	expires = time.Now().Add(time.Duration(s.urlTTLHours) * time.Hour).Unix()
	sig := s.Sign(internalPath, strconv.FormatInt(expires, 10))
	url = fmt.Sprintf("/cdn%s?expires=%d&signature=%s", internalPath, expires, sig)
	return url, expires
}

func (s *Signer) TTLHours() int {
	return s.urlTTLHours
}
