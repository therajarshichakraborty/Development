package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

type User struct {
	ID           string
	Email        string
	PasswordHash string
	Salt         string
}

type TokenClaims struct {
	UserID string `json:"sub"`
	Email  string `json:"email"`
	Exp    int64  `json:"exp"`
}

type AuthService struct {
	mu        sync.RWMutex
	users     map[string]User
	secretKey []byte
	tokenTTL  time.Duration
}

func NewAuthService(secret string, ttl time.Duration) *AuthService {
	return &AuthService{
		users:     make(map[string]User),
		secretKey: []byte(secret),
		tokenTTL:  ttl,
	}
}

func (s *AuthService) Register(email, password string) (User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || len(password) < 6 {
		return User{}, errors.New("invalid email or password")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[email]; exists {
		return User{}, errors.New("user already exists")
	}

	id, err := generateRandomHex(16)
	if err != nil {
		return User{}, err
	}

	salt, err := generateRandomHex(16)
	if err != nil {
		return User{}, err
	}

	user := User{
		ID:           id,
		Email:        email,
		PasswordHash: hashPassword(password, salt),
		Salt:         salt,
	}

	s.users[email] = user
	return user, nil
}

func (s *AuthService) Login(email, password string) (string, error) {
	email = strings.TrimSpace(strings.ToLower(email))

	s.mu.RLock()
	user, exists := s.users[email]
	s.mu.RUnlock()

	if !exists {
		return "", errors.New("invalid credentials")
	}

	expectedHash := hashPassword(password, user.Salt)
	if subtle.ConstantTimeCompare([]byte(expectedHash), []byte(user.PasswordHash)) != 1 {
		return "", errors.New("invalid credentials")
	}

	return s.GenerateToken(user)
}

func (s *AuthService) GenerateToken(user User) (string, error) {
	header := `{"alg":"HS256","typ":"JWT"}`
	encodedHeader := base64.RawURLEncoding.EncodeToString([]byte(header))

	claims := TokenClaims{
		UserID: user.ID,
		Email:  user.Email,
		Exp:    time.Now().Add(s.tokenTTL).Unix(),
	}

	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	encodedClaims := base64.RawURLEncoding.EncodeToString(claimsJSON)

	unsigned := encodedHeader + "." + encodedClaims
	signature := s.sign(unsigned)

	return unsigned + "." + signature, nil
}

func (s *AuthService) VerifyToken(token string) (*TokenClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("invalid token format")
	}

	unsigned := parts[0] + "." + parts[1]
	expectedSig := s.sign(unsigned)

	if subtle.ConstantTimeCompare([]byte(parts[2]), []byte(expectedSig)) != 1 {
		return nil, errors.New("invalid token signature")
	}

	claimsJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("invalid token payload")
	}

	var claims TokenClaims
	if err := json.Unmarshal(claimsJSON, &claims); err != nil {
		return nil, errors.New("invalid token claims")
	}

	if time.Now().Unix() > claims.Exp {
		return nil, errors.New("token expired")
	}

	return &claims, nil
}

func (s *AuthService) sign(data string) string {
	h := hmac.New(sha256.New, s.secretKey)
	h.Write([]byte(data))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}

func hashPassword(password, salt string) string {
	h := sha256.New()
	h.Write([]byte(salt + ":" + password))
	return hex.EncodeToString(h.Sum(nil))
}

func generateRandomHex(numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func main() {
	auth := NewAuthService("super-secret-signing-key", 15*time.Minute)

	user, err := auth.Register("alice@example.com", "secret123")
	if err != nil {
		panic(err)
	}
	fmt.Println("Registered:", user.ID, user.Email)

	token, err := auth.Login("alice@example.com", "secret123")
	if err != nil {
		panic(err)
	}
	fmt.Println("Token:", token)

	claims, err := auth.VerifyToken(token)
	if err != nil {
		panic(err)
	}
	fmt.Println("Verified Claims:", claims.UserID, claims.Email, claims.Exp)
}
