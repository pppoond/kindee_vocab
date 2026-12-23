package supabase

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrJWTExpired            = errors.New("jwt token expired")
	ErrJWTVerifierFallback   = errors.New("jwt local verification skipped; fallback to remote auth")
)

type jwksResponse struct {
	Keys []jwkKey `json:"keys"`
}

type jwkKey struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
	N   string `json:"n"`
	E   string `json:"e"`
}

type supabaseJWTClaims struct {
	Email string `json:"email"`
	Role  string `json:"role"`
	jwt.RegisteredClaims
}

// JWTVerifier verifies Supabase access tokens locally using cached JWKS public keys (0 network round-trips).
type JWTVerifier struct {
	jwksURL     string
	issuer      string
	httpClient  *http.Client
	mu          sync.RWMutex
	keys        map[string]interface{}
	lastFetched time.Time
}

func NewJWTVerifier(supabaseURL string) *JWTVerifier {
	base := strings.TrimRight(strings.TrimSpace(supabaseURL), "/")
	v := &JWTVerifier{
		jwksURL: base + "/auth/v1/.well-known/jwks.json",
		issuer:  base + "/auth/v1",
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		keys: make(map[string]interface{}),
	}
	// Warm up JWKS cache in the background at startup (non-blocking)
	if base != "" {
		go func() {
			if err := v.refresh(); err != nil {
				log.Printf("[auth] initial JWKS fetch warning: %v", err)
			} else {
				log.Printf("[auth] loaded Supabase JWKS for local JWT verification")
			}
		}()
	}
	return v
}

func (v *JWTVerifier) refresh() error {
	resp, err := v.httpClient.Get(v.jwksURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("jwks returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}

	var doc jwksResponse
	if err := json.Unmarshal(body, &doc); err != nil {
		return err
	}

	parsed := make(map[string]interface{}, len(doc.Keys))
	for _, k := range doc.Keys {
		switch k.Kty {
		case "EC":
			pub, err := parseECPublicKey(k)
			if err == nil {
				parsed[k.Kid] = pub
			}
		case "RSA":
			pub, err := parseRSAPublicKey(k)
			if err == nil {
				parsed[k.Kid] = pub
			}
		}
	}

	if len(parsed) == 0 {
		return errors.New("no usable keys found in JWKS")
	}

	v.mu.Lock()
	v.keys = parsed
	v.lastFetched = time.Now()
	v.mu.Unlock()
	return nil
}

func (v *JWTVerifier) getKey(kid string) (interface{}, error) {
	v.mu.RLock()
	key, ok := v.keys[kid]
	stale := time.Since(v.lastFetched) > time.Hour
	canRetry := time.Since(v.lastFetched) > time.Minute
	v.mu.RUnlock()

	if ok && !stale {
		return key, nil
	}

	if !ok && !canRetry {
		return nil, ErrJWTVerifierFallback
	}

	if err := v.refresh(); err != nil {
		if ok {
			return key, nil
		}
		return nil, ErrJWTVerifierFallback
	}

	v.mu.RLock()
	key, ok = v.keys[kid]
	v.mu.RUnlock()
	if !ok {
		return nil, ErrJWTVerifierFallback
	}
	return key, nil
}

func (v *JWTVerifier) Verify(tokenStr string) (*AuthUser, error) {
	if v == nil || v.jwksURL == "" || tokenStr == "" {
		return nil, ErrJWTVerifierFallback
	}

	claims := &supabaseJWTClaims{}
	token, err := jwt.ParseWithClaims(
		tokenStr,
		claims,
		func(t *jwt.Token) (interface{}, error) {
			alg, _ := t.Header["alg"].(string)
			switch alg {
			case "ES256", "ES384", "RS256":
			default:
				// e.g. HS256 legacy tokens -> fall back to remote Supabase Auth
				return nil, ErrJWTVerifierFallback
			}
			kid, _ := t.Header["kid"].(string)
			if kid == "" {
				return nil, ErrJWTVerifierFallback
			}
			return v.getKey(kid)
		},
		jwt.WithIssuer(v.issuer),
		jwt.WithLeeway(5*time.Second),
	)

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrJWTExpired
		}
		if errors.Is(err, ErrJWTVerifierFallback) {
			return nil, ErrJWTVerifierFallback
		}
		return nil, err
	}

	if !token.Valid || claims.Subject == "" {
		return nil, errors.New("invalid jwt claims")
	}

	return &AuthUser{
		ID:    claims.Subject,
		Email: claims.Email,
		Role:  claims.Role,
	}, nil
}

func parseECPublicKey(k jwkKey) (*ecdsa.PublicKey, error) {
	var curve elliptic.Curve
	switch k.Crv {
	case "P-256":
		curve = elliptic.P256()
	case "P-384":
		curve = elliptic.P384()
	default:
		return nil, fmt.Errorf("unsupported EC curve %q", k.Crv)
	}

	xb, err := base64.RawURLEncoding.DecodeString(k.X)
	if err != nil {
		return nil, err
	}
	yb, err := base64.RawURLEncoding.DecodeString(k.Y)
	if err != nil {
		return nil, err
	}

	return &ecdsa.PublicKey{
		Curve: curve,
		X:     new(big.Int).SetBytes(xb),
		Y:     new(big.Int).SetBytes(yb),
	}, nil
}

func parseRSAPublicKey(k jwkKey) (*rsa.PublicKey, error) {
	nb, err := base64.RawURLEncoding.DecodeString(k.N)
	if err != nil {
		return nil, err
	}
	eb, err := base64.RawURLEncoding.DecodeString(k.E)
	if err != nil {
		return nil, err
	}

	var e int
	for _, b := range eb {
		e = (e << 8) | int(b)
	}
	if e == 0 {
		return nil, errors.New("invalid RSA exponent")
	}

	return &rsa.PublicKey{
		N: new(big.Int).SetBytes(nb),
		E: e,
	}, nil
}
