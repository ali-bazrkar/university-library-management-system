package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"

	"library/internal/domain"
)

type HMACTokenIssuer struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

type tokenPayload struct {
	UID  int64       `json:"uid"`
	Role domain.Role `json:"role"`
	Exp  int64       `json:"exp"`
}

func NewHMACTokenIssuer(secret string) *HMACTokenIssuer {
	return &HMACTokenIssuer{
		secret: []byte(secret),
		ttl:    24 * time.Hour,
		now:    time.Now,
	}
}

func (i *HMACTokenIssuer) Issue(userID int64, role domain.Role) (string, error) {
	p := tokenPayload{
		UID:  userID,
		Role: role,
		Exp:  i.now().Add(i.ttl).Unix(),
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(raw)
	mac := hmac.New(sha256.New, i.secret)
	_, _ = mac.Write([]byte(payload))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return payload + "." + sig, nil
}

func (i *HMACTokenIssuer) Parse(token string) (int64, domain.Role, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return 0, "", domain.ErrInvalidCredentials
	}
	mac := hmac.New(sha256.New, i.secret)
	_, _ = mac.Write([]byte(parts[0]))
	expected := mac.Sum(nil)
	got, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || !hmac.Equal(expected, got) {
		return 0, "", domain.ErrInvalidCredentials
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return 0, "", domain.ErrInvalidCredentials
	}
	var p tokenPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return 0, "", domain.ErrInvalidCredentials
	}
	if i.now().Unix() > p.Exp {
		return 0, "", domain.ErrInvalidCredentials
	}
	return p.UID, p.Role, nil
}
