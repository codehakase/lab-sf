package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
)

const (
	tokenIssuer   = "https://id.payroll.test"
	tokenAudience = "payroll-api"
	tokenTTL      = 15 * time.Minute
)

var signingSecret = []byte("lab-signing-secret-not-for-production")

type Claims struct {
	Iss     string `json:"iss"`
	Aud     string `json:"aud"`
	Sub     string `json:"sub"`
	Cid     string `json:"cid"`
	Role    string `json:"role"`
	Support string `json:"support,omitempty"`
	Iat     int64  `json:"iat"`
	Exp     int64  `json:"exp"`
}

type Actor struct {
	EmployeeID string `json:"employee_id"`
	CompanyID  string `json:"company_id"`
	Role       string `json:"role"`
	SupportFor string `json:"support_for,omitempty"`
}

type jwtHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

func b64(in []byte) string            { return base64.RawURLEncoding.EncodeToString(in) }
func unb64(in string) ([]byte, error) { return base64.RawURLEncoding.DecodeString(in) }

func hs256(body string) []byte {
	m := hmac.New(sha256.New, signingSecret)
	m.Write([]byte(body))
	return m.Sum(nil)
}

func Sign(c Claims) (string, error) {
	h, err := json.Marshal(jwtHeader{Alg: "HS256", Typ: "JWT"})
	if err != nil {
		return "", err
	}
	p, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	body := b64(h) + "." + b64(p)
	return body + "." + b64(hs256(body)), nil
}

func Verify(token string) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("malformed token")
	}

	rawHeader, err := unb64(parts[0])
	if err != nil {
		return nil, errors.New("malformed header")
	}
	var h jwtHeader
	if err := json.Unmarshal(rawHeader, &h); err != nil {
		return nil, errors.New("malformed header")
	}
	if h.Alg != "HS256" {
		return nil, errors.New("unexpected alg: " + h.Alg)
	}

	sig, err := unb64(parts[2])
	if err != nil {
		return nil, errors.New("malformed signature")
	}
	if !hmac.Equal(sig, hs256(parts[0]+"."+parts[1])) {
		return nil, errors.New("bad signature")
	}

	rawClaims, err := unb64(parts[1])
	if err != nil {
		return nil, errors.New("malformed claims")
	}
	var c Claims
	if err := json.Unmarshal(rawClaims, &c); err != nil {
		return nil, errors.New("malformed claims")
	}

	if c.Iss != tokenIssuer {
		return nil, errors.New("wrong issuer")
	}
	if c.Aud != tokenAudience {
		return nil, errors.New("token not meant for this API")
	}
	if time.Now().Unix() >= c.Exp {
		return nil, errors.New("token expired")
	}

	return &c, nil
}

func claimsFor(e *Employee) Claims {
	now := time.Now()
	return Claims{
		Iss:  tokenIssuer,
		Aud:  tokenAudience,
		Sub:  e.ID,
		Cid:  e.CompanyID,
		Role: e.Role,
		Iat:  now.Unix(),
		Exp:  now.Add(tokenTTL).Unix(),
	}
}

type ctxKey string

const actorKey ctxKey = "actor"

func Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			writeErr(w, http.StatusUnauthorized, "missing bearer token")
			return
		}

		claims, err := Verify(strings.TrimPrefix(auth, "Bearer "))
		if err != nil {
			writeErr(w, http.StatusUnauthorized, err.Error())
			return
		}

		actor := &Actor{
			EmployeeID: claims.Sub,
			CompanyID:  claims.Cid,
			Role:       claims.Role,
			SupportFor: claims.Support,
		}

		ctx := context.WithValue(r.Context(), actorKey, actor)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func actorFrom(ctx context.Context) *Actor {
	a, _ := ctx.Value(actorKey).(*Actor)
	return a
}

func RequestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s auth=%q", r.Method, r.URL.Path, r.Header.Get("Authorization"))
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
